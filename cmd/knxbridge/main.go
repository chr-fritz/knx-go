// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/chr-fritz/knx-go/knx"
	"github.com/chr-fritz/knx-go/knx/cemi"
	"github.com/chr-fritz/knx-go/knx/knxnet"
)

type relay interface {
	relay(data cemi.LData) error

	Inbound() <-chan cemi.Message
	Close()
}

type reqRelay struct {
	*knx.Tunnel
}

func (relay reqRelay) relay(data cemi.LData) error {
	return relay.Send(&cemi.LDataReq{LData: data})
}

type indRelay struct {
	*knx.Router
}

func (relay indRelay) relay(data cemi.LData) error {
	return relay.Send(&cemi.LDataInd{LData: data})
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s <gateway addr> <other addr>\n", os.Args[0])
}

func main() {
	if len(os.Args) < 3 {
		printUsage()
		return
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	gatewayAddr := os.Args[1]
	otherAddr := os.Args[2]

	// Loop for ever. Failures don't matter, we'll always retry.
	for {
		br, err := newBridge(gatewayAddr, otherAddr, logger)
		if err != nil {
			warnAboutSide(logger, "bridge creation failed", err)

			time.Sleep(time.Second)
			continue
		}

		err = br.serve()
		warnAboutSide(logger, "bridge terminated", err)

		br.close()

		time.Sleep(time.Second)
	}
}

var errInboundClosed = errors.New("inbound channel closed")

// A sideError is the failure of one side of the bridge.
type sideError struct {
	side  slog.Attr
	cause error
}

func (err *sideError) Error() string {
	return fmt.Sprintf("%v: %v", err.side, err.cause)
}

func (err *sideError) Unwrap() error {
	return err.cause
}

func warnAboutSide(logger *slog.Logger, message string, err error) {
	if failed, ok := errors.AsType[*sideError](err); ok {
		logger.Warn(message, failed.side, "reason", failed.cause)
		return
	}
	logger.Warn(message, "reason", err)
}

type bridge struct {
	gatewaySide slog.Attr
	tunnel      *knx.Tunnel
	otherSide   slog.Attr
	other       relay
	logger      *slog.Logger
}

func newBridge(gatewayAddr, otherAddr string, logger *slog.Logger) (*bridge, error) {
	tunnelConfig := knx.DefaultTunnelConfig
	tunnelConfig.Logger = logger
	gatewaySide := slog.String("server", gatewayAddr)
	otherSide := slog.String("server", otherAddr)

	// Instantiate tunnel connection.
	tunnel, err := knx.NewTunnel(gatewayAddr, knxnet.TunnelLayerData, tunnelConfig)
	if err != nil {
		return nil, &sideError{gatewaySide, err}
	}

	var other relay

	addr, err := net.ResolveUDPAddr("udp4", otherAddr)
	if err != nil {
		tunnel.Close()
		return nil, &sideError{otherSide, err}
	}

	if addr.IP.IsMulticast() {
		otherSide = slog.String("multicastAddress", otherAddr)
		// Instantiate routing facilities. MulticastLoopback is disabled by default.
		routerConfig := knx.DefaultRouterConfig
		routerConfig.Logger = logger
		router, err := knx.NewRouter(otherAddr, routerConfig)
		if err != nil {
			tunnel.Close()
			return nil, &sideError{otherSide, err}
		}

		other = indRelay{router}
	} else {
		// Instantiate tunnel connection.
		otherTunnel, err := knx.NewTunnel(otherAddr, knxnet.TunnelLayerData, tunnelConfig)
		if err != nil {
			tunnel.Close()
			return nil, &sideError{otherSide, err}
		}

		other = reqRelay{otherTunnel}
	}

	return &bridge{gatewaySide, tunnel, otherSide, other, logger}, nil
}

func (br *bridge) serve() error {
	for {
		select {
		// Receive message from gateway.
		case msg, open := <-br.tunnel.Inbound():
			if !open {
				return &sideError{br.gatewaySide, errInboundClosed}
			}

			if ind, ok := msg.(*cemi.LDataInd); ok {
				br.logRelay(ind.LData)
				if err := br.other.relay(ind.LData); err != nil {
					return &sideError{br.otherSide, err}
				}
			}

		// Receive message from router.
		case msg, open := <-br.other.Inbound():
			if !open {
				return &sideError{br.otherSide, errInboundClosed}
			}

			if ind, ok := msg.(*cemi.LDataInd); ok {
				br.logRelay(ind.LData)
				if err := br.tunnel.Send(&cemi.LDataReq{LData: ind.LData}); err != nil {
					return &sideError{br.gatewaySide, err}
				}
			}
		}
	}
}

func (br *bridge) logRelay(data cemi.LData) {
	var destination fmt.Stringer = cemi.IndividualAddr(data.Destination)
	if data.Control2.IsGroupAddr() {
		destination = cemi.GroupAddr(data.Destination)
	}
	br.logger.Debug("relaying telegram", "source", data.Source, "destination", destination)
}

func (br *bridge) close() {
	br.tunnel.Close()
	br.other.Close()
}
