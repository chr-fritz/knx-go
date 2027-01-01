// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package knxnet

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"golang.org/x/net/ipv4"
)

// headerSize is the length of a KNXnet/IP header in bytes.
const headerSize = 6

// A Socket is a socket, duh.
type Socket interface {
	Send(payload ServicePackable) error
	Inbound() <-chan Service
	Close() error
	LocalAddr() net.Addr
}

// A SocketOption configures a socket when it is created.
type SocketOption func(*socketOptions)

type socketOptions struct {
	logger *slog.Logger
}

// WithLogger sets the logger of a socket. Without a logger, or with nil, the socket logs nothing.
func WithLogger(logger *slog.Logger) SocketOption {
	return func(options *socketOptions) {
		options.logger = logger
	}
}

func newSocketOptions(opts []SocketOption) socketOptions {
	var options socketOptions
	for _, opt := range opts {
		opt(&options)
	}
	if options.logger == nil {
		options.logger = slog.New(slog.DiscardHandler)
	}
	return options
}

// TunnelSocket is a UDP socket for KNXnet/IP packet exchange.
type TunnelSocket struct {
	conn    net.Conn
	inbound <-chan Service

	// disconnecting is set once a disconnect request was sent. The gateway may then end the
	// connection before Close does.
	disconnecting *atomic.Bool
}

// DialTunnelUDP creates a new Socket which can used to exchange KNXnet/IP packets with a single
// endpoint through UDP.
func DialTunnelUDP(address string, opts ...SocketOption) (*TunnelSocket, error) {
	addr, err := net.ResolveUDPAddr("udp4", address)
	if err != nil {
		return nil, err
	}

	if addr.IP.IsMulticast() {
		return nil, fmt.Errorf("cannot tunnel to multicast address")
	}

	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return nil, err
	}

	conn.SetDeadline(time.Time{})

	inbound := make(chan Service)
	disconnecting := new(atomic.Bool)
	go serveUDPSocket(conn, addr, inbound, newSocketOptions(opts).logger, disconnecting)

	return &TunnelSocket{conn, inbound, disconnecting}, nil
}

// DialTunnelTCP creates a new Socket which can used to exchange KNXnet/IP packets with a single
// endpoint through TCP.
func DialTunnelTCP(address string, opts ...SocketOption) (*TunnelSocket, error) {
	addr, err := net.ResolveTCPAddr("tcp4", address)
	if err != nil {
		return nil, err
	}

	if addr.IP.IsMulticast() {
		return nil, fmt.Errorf("cannot tunnel to multicast address")
	}

	conn, err := net.DialTCP("tcp4", nil, addr)
	if err != nil {
		return nil, err
	}

	conn.SetDeadline(time.Time{})

	inbound := make(chan Service)
	disconnecting := new(atomic.Bool)
	go serveTCPSocket(conn, addr, inbound, newSocketOptions(opts).logger, disconnecting)

	return &TunnelSocket{conn, inbound, disconnecting}, nil
}

// Send transmits a KNXnet/IP packet.
func (sock *TunnelSocket) Send(payload ServicePackable) error {
	if _, ok := payload.(*DiscReq); ok {
		sock.disconnecting.Store(true)
	}

	buffer := make([]byte, Size(payload))
	Pack(buffer, payload)

	// Transmission of the buffer contents.
	_, err := sock.conn.Write(buffer)
	return err
}

// Inbound provides a channel from which you can retrieve incoming packets.
func (sock *TunnelSocket) Inbound() <-chan Service {
	return sock.inbound
}

// Close shuts the socket down. This will indirectly terminate the associated workers.
func (sock *TunnelSocket) Close() error {
	return sock.conn.Close()
}

// LocalAddr returns the local UDP address.
func (sock *TunnelSocket) LocalAddr() net.Addr {
	return sock.conn.LocalAddr()
}

// RouterSocket is a UDP socket for KNXnet/IP packet exchange.
type RouterSocket struct {
	conn    *net.UDPConn
	addr    *net.UDPAddr
	inbound <-chan Service
}

// ListenRouter creates a new Socket which can be used to exchange KNXnet/IP packets with
// multiple endpoints.
func ListenRouter(multicastAddress string, opts ...SocketOption) (*RouterSocket, error) {
	return ListenRouterOnInterface(nil, multicastAddress, false, opts...)
}

// ListenRouterOnInterface creates a new Socket which can be used to exchange KNXnet/IP packets with
// multiple endpoints. The interface is used to send or listen for KNXnet/IP packets. If the
// interface is nil, the system chooses one. Set it on a computer with several networks, because the
// system may choose the wrong one.
func ListenRouterOnInterface(ifi *net.Interface, multicastAddress string, multicastLoopbackEnabled bool, opts ...SocketOption) (*RouterSocket, error) {
	addr, err := net.ResolveUDPAddr("udp4", multicastAddress)
	if err != nil {
		return nil, err
	}

	conn, err := listenMulticast(ifi, addr)
	if err != nil {
		return nil, err
	}
	pc := ipv4.NewPacketConn(conn)

	logger := newSocketOptions(opts).logger
	// Just for logging purposes.
	if loopOn, err := pc.MulticastLoopback(); err == nil {
		logger.Debug("default multicast loopback", "enabled", loopOn)
	}
	// Setup interface with Multicast Loopback enabled if desired.
	if err := pc.SetMulticastLoopback(multicastLoopbackEnabled); err != nil {
		logger.Warn("multicast loopback not set", "reason", err)
	} else {
		logger.Debug("multicast loopback set", "enabled", multicastLoopbackEnabled)
	}

	conn.SetDeadline(time.Time{})

	inbound := make(chan Service)
	go serveUDPSocket(conn, nil, inbound, logger, new(atomic.Bool))

	return &RouterSocket{conn, addr, inbound}, nil
}

func listenMulticast(ifi *net.Interface, addr *net.UDPAddr) (*net.UDPConn, error) {
	// JoinGroup without an interface passes the index 0, which macOS rejects. ListenMulticastUDP
	// joins with a socket option that lets every system choose.
	if ifi == nil {
		return net.ListenMulticastUDP("udp4", nil, addr)
	}

	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return nil, err
	}
	if err := ipv4.NewPacketConn(conn).JoinGroup(ifi, addr); err != nil {
		return nil, err
	}
	return conn, nil
}

// Addr returns the multicast destination address.
func (sock *RouterSocket) Addr() *net.UDPAddr {
	return sock.addr
}

// Send transmits a KNXnet/IP packet.
func (sock *RouterSocket) Send(payload ServicePackable) error {
	buffer := make([]byte, Size(payload))
	Pack(buffer, payload)

	// Transmission of the buffer contents
	_, err := sock.conn.WriteToUDP(buffer, sock.addr)
	return err
}

// Inbound provides a channel from which you can retrieve incoming packets.
func (sock *RouterSocket) Inbound() <-chan Service {
	return sock.inbound
}

// Close shuts the socket down. This will indirectly terminate the associated workers.
func (sock *RouterSocket) Close() error {
	return sock.conn.Close()
}

// LocalAddr returns the local UDP address.
func (sock *RouterSocket) LocalAddr() net.Addr {
	return sock.conn.LocalAddr()
}

// serveUDPSocket is the receiver worker for a UDP socket.
func serveUDPSocket(
	conn *net.UDPConn, addr *net.UDPAddr, inbound chan<- Service, logger *slog.Logger, disconnecting *atomic.Bool,
) {
	logger.Debug("socket worker started")

	// A closed inbound channel indicates to its readers that the worker has terminated.
	defer close(inbound)
	defer logger.Debug("socket worker exited")

	buffer := [1024]byte{}

	for {
		len, sender, err := conn.ReadFromUDP(buffer[:])
		if err != nil {
			logReadError(logger, err, disconnecting.Load())
			return
		}

		// Discard empty frames
		if len == 0 {
			logger.Debug("empty frame discarded")
			continue
		}

		// Validate sender origin if necessary.
		if addr != nil && (!addr.IP.Equal(sender.IP) || addr.Port != sender.Port) {
			logger.Debug("frame of another sender discarded", "sender", sender.String())
			continue
		}

		var payload Service
		_, err = Unpack(buffer[:len], &payload)
		if err != nil {
			logger.Warn("invalid frame discarded", "reason", err)
			continue
		}

		inbound <- payload
	}
}

// serveTCPSocket is the receiver worker for a TCP socket.
func serveTCPSocket(
	conn *net.TCPConn, addr *net.TCPAddr, inbound chan<- Service, logger *slog.Logger, disconnecting *atomic.Bool,
) {
	logger.Debug("socket worker started")

	// A closed inbound channel indicates to its readers that the worker has terminated.
	defer close(inbound)
	defer logger.Debug("socket worker exited")

	connBuffer := bufio.NewReader(conn)

	for {
		header, err := connBuffer.Peek(headerSize)
		if err != nil {
			logReadError(logger, err, disconnecting.Load())
			return
		}

		var serviceID ServiceID
		var totalLen uint16

		_, err = UnpackHeader(header, &serviceID, &totalLen)
		if err != nil {
			logger.Warn("invalid frame header", "reason", err)
			return
		}

		// Without a valid length the start of the next frame is unknown.
		if totalLen < headerSize {
			logger.Warn("invalid frame header", "reason", "length is shorter than the header", "length", totalLen)
			return
		}

		buffer := make([]byte, totalLen)
		len, err := io.ReadFull(connBuffer, buffer)
		if err != nil {
			logReadError(logger, err, disconnecting.Load())
			return
		}

		// Discard empty frames
		if len == 0 {
			logger.Debug("empty frame discarded")
			continue
		}

		var payload Service
		_, err = Unpack(buffer[:len], &payload)
		if err != nil {
			logger.Warn("invalid frame discarded", "reason", err)
			continue
		}

		inbound <- payload
	}
}

// logReadError logs why a worker stops reading. Only an end that the owner asked for is no warning.
func logReadError(logger *slog.Logger, err error, disconnecting bool) {
	level := slog.LevelWarn
	if disconnecting || errors.Is(err, net.ErrClosed) {
		level = slog.LevelDebug
	}
	logger.Log(context.Background(), level, "socket read failed", "reason", err)
}
