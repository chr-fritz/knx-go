// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package knx

import (
	"net"
	"runtime"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/chr-fritz/knx-go/knx/cemi"
	"github.com/chr-fritz/knx-go/knx/knxnet"
)

func makeTunnelConn(
	sock knxnet.Socket,
	config TunnelConfig,
	channel uint8,
) *Tunnel {
	return &Tunnel{
		sock:    sock,
		config:  config,
		channel: channel,
		ack:     make(chan *knxnet.TunnelRes),
		inbound: make(chan cemi.Message, 100),
	}
}

func TestTunnelConn_requestConn(t *testing.T) {
	// Socket was closed before anything could be done.
	t.Run("SendFails", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer gateway.Close()

		client.Close()

		conn := Tunnel{
			sock:   client,
			config: DefaultTunnelConfig,
		}

		err := conn.requestConn()
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	// Context is done.
	t.Run("Timeout", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer client.Close()
		defer gateway.Close()

		config := DefaultTunnelConfig
		config.ResponseTimeout = 1

		conn := Tunnel{
			sock:   client,
			config: config,
		}

		err := conn.requestConn()
		if err != errResponseTimeout {
			t.Fatalf("Expected error %v, got %v", errResponseTimeout, err)
		}
	})

	// Socket is closed before first resend.
	t.Run("ResendFails", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			<-gateway.Inbound()

			client.Close()
			gateway.Close()
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			config := DefaultTunnelConfig
			config.ResendInterval = 1

			conn := Tunnel{
				sock:   client,
				config: config,
			}

			err := conn.requestConn()
			if err == nil {
				t.Fatal("Should not succeed")
			}
		})
	})

	// The gateway responds to the connection request.
	t.Run("Resend", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			<-gateway.Inbound()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnReq); ok {
				gateway.sendAny(&knxnet.ConnRes{
					Channel: 1,
					Status:  knxnet.NoError,
					Control: req.Control,
				})
			} else {
				t.Fatalf("Unexpected incoming message type: %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			config := DefaultTunnelConfig
			config.ResendInterval = 1

			conn := Tunnel{
				sock:   client,
				config: config,
			}

			err := conn.requestConn()
			if err != nil {
				t.Fatal(err)
			}
		})
	})

	// Inbound channel is closed.
	t.Run("InboundClosed", func(t *testing.T) {
		client, gatway := newDummySockets()
		defer gatway.Close()
		defer client.Close()

		client.closeIn()

		conn := Tunnel{
			sock:   client,
			config: DefaultTunnelConfig,
		}

		err := conn.requestConn()
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	// The gateway responds to the connection request.
	t.Run("Ok - without local address", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnReq); ok {

				expectedHostInfo := knxnet.HostInfo{
					Protocol: knxnet.UDP4,
				}

				if !expectedHostInfo.Equals(req.Control) || !expectedHostInfo.Equals(req.Tunnel) {
					t.Fatalf("Unexpected host for request: %+v", req)
				}

				gateway.sendAny(&knxnet.ConnRes{
					Channel: 1,
					Status:  knxnet.NoError,
					Control: req.Control,
				})
			} else {
				t.Fatalf("Unexpected incoming message type: %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := Tunnel{
				sock:   client,
				config: DefaultTunnelConfig,
			}

			err := conn.requestConn()
			if err != nil {
				t.Fatal(err)
			}
		})
	})

	// The gateway responds to the connection request with local address.
	t.Run("Ok - with local address", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnReq); ok {

				expectedHostInfo := knxnet.HostInfo{
					Protocol: knxnet.UDP4,
					Address:  [4]byte{192, 168, 1, 82},
					Port:     4321,
				}

				if !expectedHostInfo.Equals(req.Control) || !expectedHostInfo.Equals(req.Tunnel) {
					t.Fatalf("Unexpected host for request: %+v", req)
				}

				gateway.sendAny(&knxnet.ConnRes{
					Channel: 1,
					Status:  knxnet.NoError,
					Control: req.Control,
				})
			} else {
				t.Fatalf("Unexpected incoming message type: %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := Tunnel{
				sock: client,
				config: TunnelConfig{
					ResendInterval:    500 * time.Millisecond,
					HeartbeatInterval: 1 * time.Second,
					ResponseTimeout:   1 * time.Second,
					SendLocalAddress:  true,
				},
			}

			err := conn.requestConn()
			if err != nil {
				t.Fatal(err)
			}
		})
	})

	// The gateway is only busy for the first attempt.
	t.Run("Busy", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnReq); ok {
				gateway.sendAny(&knxnet.ConnRes{
					Channel: 0,
					Status:  knxnet.ErrNoMoreConnections,
					Control: req.Control,
				})
			} else {
				t.Fatalf("Unexpected incoming message type: %T", msg)
			}

			msg = <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnReq); ok {
				gateway.sendAny(&knxnet.ConnRes{
					Channel: 1,
					Status:  knxnet.NoError,
					Control: req.Control,
				})
			} else {
				t.Fatalf("Unexpected incoming message type: %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			config := DefaultTunnelConfig
			config.ResendInterval = 1

			conn := Tunnel{
				sock:   client,
				config: config,
			}

			err := conn.requestConn()
			if err != nil {
				t.Fatal(err)
			}
		})
	})

	// The gateway doesn't supported the requested connection type.
	t.Run("Unsupported", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnReq); ok {
				gateway.sendAny(&knxnet.ConnRes{
					Channel: 0,
					Status:  knxnet.ErrConnectionType,
					Control: req.Control,
				})
			} else {
				t.Fatalf("Unexpected incoming message type: %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := Tunnel{
				sock:   client,
				config: DefaultTunnelConfig,
			}

			err := conn.requestConn()
			if err != knxnet.ErrCode(knxnet.ErrConnectionType) {
				t.Fatalf("Expected error %v, got %v", knxnet.ErrConnectionType, err)
			}
		})
	})
}

func TestTunnelConn_requestState(t *testing.T) {
	t.Run("SendFails", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer gateway.Close()

		client.Close()

		conn := makeTunnelConn(client, DefaultTunnelConfig, 1)

		_, err := conn.requestConnState(&knxnet.ConnStateReq{Channel: 1}, make(chan knxnet.ErrCode))
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	t.Run("CancelledContext", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer client.Close()
		defer gateway.Close()

		config := DefaultTunnelConfig
		config.ResponseTimeout = 1

		conn := makeTunnelConn(client, config, 1)

		_, err := conn.requestConnState(&knxnet.ConnStateReq{Channel: 1}, make(chan knxnet.ErrCode))
		if err != errResponseTimeout {
			t.Fatalf("Expected error %v, got %v", errResponseTimeout, err)
		}
	})

	t.Run("ResendFails", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			<-gateway.Inbound()
			client.closeOut()
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			config := DefaultTunnelConfig
			config.ResendInterval = 1

			conn := makeTunnelConn(client, config, 1)

			_, err := conn.requestConnState(&knxnet.ConnStateReq{Channel: 1}, make(chan knxnet.ErrCode))
			if err == nil {
				t.Fatal("Should not succeed")
			}
		})
	})

	t.Run("Resend", func(t *testing.T) {
		client, gateway := newDummySockets()

		const channel uint8 = 1
		heartbeat := make(chan knxnet.ErrCode)

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			<-gateway.Inbound()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnStateReq); ok {
				if req.Channel != channel {
					t.Error("Mismatching channel")
				}

				if req.Status != 0 {
					t.Error("Non-null request status")
				}

				heartbeat <- knxnet.NoError
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			config := DefaultTunnelConfig
			config.ResendInterval = 1

			conn := makeTunnelConn(client, config, channel)

			state, err := conn.requestConnState(&knxnet.ConnStateReq{Channel: channel}, heartbeat)

			if err != nil {
				t.Fatal(err)
			}

			if state != knxnet.NoError {
				t.Fatalf("Unexpected connection state: %v", state)
			}
		})
	})

	t.Run("InboundClosed", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer client.Close()
		defer gateway.Close()

		heartbeat := make(chan knxnet.ErrCode)
		close(heartbeat)

		conn := makeTunnelConn(client, DefaultTunnelConfig, 1)

		_, err := conn.requestConnState(&knxnet.ConnStateReq{Channel: 1}, heartbeat)
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	t.Run("Ok", func(t *testing.T) {
		client, gateway := newDummySockets()

		const channel uint8 = 1
		heartbeat := make(chan knxnet.ErrCode)

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnStateReq); ok {
				if req.Channel != channel {
					t.Error("Mismatching channel")
				}

				if req.Status != 0 {
					t.Error("Non-null request status")
				}

				heartbeat <- knxnet.NoError
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := makeTunnelConn(client, DefaultTunnelConfig, channel)

			state, err := conn.requestConnState(&knxnet.ConnStateReq{Channel: channel}, heartbeat)

			if err != nil {
				t.Fatal(err)
			}

			if state != knxnet.NoError {
				t.Fatalf("Unexpected connection state: %v", state)
			}
		})
	})

	t.Run("Inactive", func(t *testing.T) {
		client, gateway := newDummySockets()

		const channel uint8 = 1
		heartbeat := make(chan knxnet.ErrCode)

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.ConnStateReq); ok {
				if req.Channel != channel {
					t.Error("Mismatching channel")
				}

				if req.Status != 0 {
					t.Error("Non-null request status")
				}

				heartbeat <- knxnet.ErrConnectionID
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := makeTunnelConn(client, DefaultTunnelConfig, channel)

			state, err := conn.requestConnState(&knxnet.ConnStateReq{Channel: channel}, heartbeat)

			if err != nil {
				t.Fatal(err)
			}

			if state != knxnet.ErrConnectionID {
				t.Fatalf("Unexpected connection state: %v", state)
			}
		})
	})
}

func TestTunnelConn_requestTunnel(t *testing.T) {
	t.Run("SendFails", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer gateway.Close()

		client.Close()

		conn := makeTunnelConn(client, DefaultTunnelConfig, 1)

		err := conn.requestTunnel(&cemi.UnsupportedMessage{})
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	t.Run("Timeout", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer client.Close()
		defer gateway.Close()

		config := DefaultTunnelConfig
		config.ResponseTimeout = 1

		conn := makeTunnelConn(client, config, 1)

		err := conn.requestTunnel(&cemi.UnsupportedMessage{})
		if err != errResponseTimeout {
			t.Fatalf("Expected %v, got %v", errResponseTimeout, err)
		}
	})

	t.Run("ResendFails", func(t *testing.T) {
		client, gateway := newDummySockets()

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			<-gateway.Inbound()
			client.closeOut()
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			config := DefaultTunnelConfig
			config.ResendInterval = 1

			conn := makeTunnelConn(client, config, 1)

			err := conn.requestTunnel(&cemi.UnsupportedMessage{})
			if err == nil {
				t.Fatal("Should not succeed")
			}
		})
	})

	t.Run("Resend", func(t *testing.T) {
		client, gateway := newDummySockets()
		ack := make(chan *knxnet.TunnelRes)

		const channel uint8 = 1

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			<-gateway.Inbound()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.TunnelReq); ok {
				if req.Channel != channel {
					t.Error("Mismatching channel")
				}

				if req.SeqNumber != 0 {
					t.Error("Expected sequence number 0, got", req.SeqNumber)
				}

				ack <- &knxnet.TunnelRes{Channel: req.Channel, SeqNumber: req.SeqNumber, Status: 0}
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			config := DefaultTunnelConfig
			config.ResendInterval = 1

			conn := makeTunnelConn(client, config, channel)
			conn.ack = ack

			err := conn.requestTunnel(&cemi.UnsupportedMessage{})
			if err != nil {
				t.Fatal(err)
			}
		})
	})

	t.Run("ClosedAckChannel", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer client.Close()
		defer gateway.Close()

		conn := makeTunnelConn(client, DefaultTunnelConfig, 1)
		close(conn.ack)

		err := conn.requestTunnel(&cemi.UnsupportedMessage{})
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	t.Run("InvalidSeqNumber", func(t *testing.T) {
		client, gateway := newDummySockets()
		ack := make(chan *knxnet.TunnelRes)

		const channel uint8 = 1

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.TunnelReq); ok {
				if req.Channel != channel {
					t.Error("Mismatching channel")
				}

				if req.SeqNumber != 0 {
					t.Error("Expected sequence number 0, got", req.SeqNumber)
				}

				ack <- &knxnet.TunnelRes{
					Channel:   req.Channel,
					SeqNumber: req.SeqNumber + 10,
					Status:    0,
				}
				close(ack)
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := makeTunnelConn(client, DefaultTunnelConfig, channel)
			conn.ack = ack

			err := conn.requestTunnel(&cemi.UnsupportedMessage{})
			if err == nil {
				t.Fatal("Should not succeed")
			}
		})
	})

	t.Run("BadStatus", func(t *testing.T) {
		client, gateway := newDummySockets()
		ack := make(chan *knxnet.TunnelRes)

		const channel uint8 = 1

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.TunnelReq); ok {
				if req.Channel != channel {
					t.Error("Mismatching channel")
				}

				if req.SeqNumber != 0 {
					t.Error("Expected sequence number 0, got", req.SeqNumber)
				}

				ack <- &knxnet.TunnelRes{Channel: req.Channel, SeqNumber: req.SeqNumber, Status: 1}
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := makeTunnelConn(client, DefaultTunnelConfig, channel)
			conn.ack = ack

			err := conn.requestTunnel(&cemi.UnsupportedMessage{})
			if err == nil {
				t.Fatal("Should not succeed")
			}
		})
	})

	t.Run("Ok", func(t *testing.T) {
		client, gateway := newDummySockets()
		ack := make(chan *knxnet.TunnelRes)

		const channel uint8 = 1

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if req, ok := msg.(*knxnet.TunnelReq); ok {
				if req.Channel != channel {
					t.Error("Mismatching channel")
				}

				if req.SeqNumber != 0 {
					t.Error("Expected sequence number 0, got", req.SeqNumber)
				}

				ack <- &knxnet.TunnelRes{Channel: req.Channel, SeqNumber: req.SeqNumber, Status: 0}
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			conn := makeTunnelConn(client, DefaultTunnelConfig, channel)
			conn.ack = ack

			err := conn.requestTunnel(&cemi.UnsupportedMessage{})
			if err != nil {
				t.Fatal(err)
			}
		})
	})
}

func TestTunnelConn_handleTunnelReq(t *testing.T) {
	t.Run("InvalidChannel", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer client.Close()
		defer gateway.Close()

		var seqNumber uint8

		conn := makeTunnelConn(client, DefaultTunnelConfig, 1)
		req := &knxnet.TunnelReq{Channel: 2, SeqNumber: 0, Payload: &cemi.UnsupportedMessage{}}

		err := conn.handleTunnelReq(req, &seqNumber)
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	t.Run("InvalidSeqNumber", func(t *testing.T) {
		client, gateway := newDummySockets()

		const (
			channel       uint8 = 1
			sendSeqNumber uint8 = 0
		)

		defer client.Close()
		defer gateway.Close()

		seqNumber := sendSeqNumber

		conn := makeTunnelConn(client, DefaultTunnelConfig, channel)
		req := &knxnet.TunnelReq{
			Channel:   channel,
			SeqNumber: seqNumber + 1,
			Payload:   &cemi.UnsupportedMessage{},
		}

		err := conn.handleTunnelReq(req, &seqNumber)
		if err == nil {
			t.Error("Should not succeed")
		}

		if seqNumber != sendSeqNumber {
			t.Error("Sequence number was modified")
		}
	})

	t.Run("Ok", func(t *testing.T) {
		client, gateway := newDummySockets()

		const (
			channel       uint8 = 1
			sendSeqNumber uint8 = 0
		)

		t.Run("Gateway", func(t *testing.T) {
			t.Parallel()

			defer gateway.Close()

			msg := <-gateway.Inbound()
			if res, ok := msg.(*knxnet.TunnelRes); ok {
				if res.Channel != channel {
					t.Error("Mismatching channel")
				}

				if res.SeqNumber != sendSeqNumber {
					t.Error("Mismatching sequence number")
				}

				if res.Status != 0 {
					t.Error("Invalid response status")
				}
			} else {
				t.Fatalf("Unexpected type %T", msg)
			}
		})

		t.Run("Worker", func(t *testing.T) {
			t.Parallel()

			defer client.Close()

			seqNumber := sendSeqNumber

			conn := makeTunnelConn(client, DefaultTunnelConfig, channel)

			req := &knxnet.TunnelReq{
				Channel:   channel,
				SeqNumber: sendSeqNumber,
				Payload:   &cemi.UnsupportedMessage{},
			}

			err := conn.handleTunnelReq(req, &seqNumber)
			if err != nil {
				t.Fatal(err)
			}

			if seqNumber != sendSeqNumber+1 {
				t.Error("Sequence number has not been increased")
			}

			<-conn.Inbound()
		})
	})
}

func TestTunnelConn_handleTunnelRes(t *testing.T) {
	t.Run("InvalidChannel", func(t *testing.T) {
		client, gateway := newDummySockets()
		defer client.Close()
		defer gateway.Close()

		conn := makeTunnelConn(client, DefaultTunnelConfig, 1)

		res := &knxnet.TunnelRes{Channel: 2, SeqNumber: 0, Status: 0}
		err := conn.handleTunnelRes(res)
		if err == nil {
			t.Fatal("Should not succeed")
		}
	})

	t.Run("Ok", func(t *testing.T) {
		client, gateway := newDummySockets()
		ack := make(chan *knxnet.TunnelRes)

		t.Run("Worker", func(t *testing.T) {
			t.Parallel()

			defer client.Close()
			defer gateway.Close()

			conn := makeTunnelConn(client, DefaultTunnelConfig, 1)
			conn.ack = ack

			res := &knxnet.TunnelRes{Channel: 1, SeqNumber: 0, Status: 0}

			err := conn.handleTunnelRes(res)
			if err != nil {
				t.Fatal(err)
			}
		})

		t.Run("Client", func(t *testing.T) {
			t.Parallel()

			res := <-ack

			if res.Channel != 1 {
				t.Error("Mismatching channel")
			}

			if res.SeqNumber != 0 {
				t.Error("Mismatching sequence number")
			}

			if res.Status != 0 {
				t.Error("Non-zero status")
			}
		})
	})
}

func TestTunnel_reconnectsAfterUnrequestedDisconnectResponse(t *testing.T) {
	gw := startUDPGateway(t, twoConnections())
	conn := openTunnel(t, gw, quietConfig(nil))
	gw.awaitConnection(t, firstChannel)

	gw.send(t, &knxnet.DiscRes{Channel: firstChannel})
	gw.awaitConnection(t, secondChannel)

	gw.send(t, groupIndication(secondChannel, 0))
	receive(t, conn.Inbound())
}

// A heartbeatSocket accepts every reconnect and leaves every heartbeat unanswered. What a heartbeat
// sends never reaches the worker of the tunnel, because that would order the two and hide a data race
// between them from the race detector.
type heartbeatSocket struct {
	inbound     chan knxnet.Service
	heartbeats  chan uint8
	connections chan struct{}
}

func newHeartbeatSocket() *heartbeatSocket {
	return &heartbeatSocket{
		inbound:     make(chan knxnet.Service, 10),
		heartbeats:  make(chan uint8, 100),
		connections: make(chan struct{}, 10),
	}
}

func (sock *heartbeatSocket) Send(request knxnet.ServicePackable) error {
	switch request := request.(type) {
	case *knxnet.ConnReq:
		sock.inbound <- new(acceptedConnection(secondChannel))
		sock.connections <- struct{}{}

	case *knxnet.ConnStateReq:
		sock.heartbeats <- request.Channel
	}
	return nil
}

func (sock *heartbeatSocket) Inbound() <-chan knxnet.Service {
	return sock.inbound
}

func (sock *heartbeatSocket) Close() error {
	return nil
}

func (sock *heartbeatSocket) LocalAddr() net.Addr {
	return &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
}

// heartbeatConfig keeps the response timeout of a heartbeat out of the tests, because a timer that
// fires also orders goroutines for the race detector.
func heartbeatConfig() TunnelConfig {
	config := quietConfig(nil)
	config.HeartbeatInterval = time.Second
	return config
}

// awaitFilled waits until the buffered channel holds a value. Receiving the value instead would order its
// sender before the test and hide a data race between them from the race detector.
func awaitFilled[T any](t *testing.T, ch <-chan T, failure string) {
	t.Helper()

	for start := time.Now(); len(ch) == 0; {
		if time.Since(start) > logTimeout {
			t.Fatal(failure)
		}
		time.Sleep(time.Microsecond)
	}
}

// Only the race detector can fail this test for the data race. A synctest bubble hides the race of the
// channel number from it.
func TestTunnel_heartbeatDuringReconnectHasNoRace(t *testing.T) {
	config := heartbeatConfig()
	config.HeartbeatInterval = 10 * time.Millisecond

	// The race detector keeps only the latest accesses, so that it can miss the race in a single round.
	const rounds = 10
	for range rounds {
		sock := newHeartbeatSocket()
		conn := serveTunnel(config, sock, make(chan cemi.Message))
		t.Cleanup(conn.Close)

		awaitFilled(t, sock.heartbeats, "the tunnel sends no heartbeat")
		sock.inbound <- &knxnet.DiscReq{Channel: firstChannel}
		receive(t, sock.connections)
		sock.inbound <- groupIndication(secondChannel, 0)
		receive(t, conn.Inbound())

		if channel := receive(t, sock.heartbeats); channel != firstChannel {
			t.Errorf("expected a heartbeat of channel %d before the reconnect, got %d", firstChannel, channel)
		}
		conn.Close()
	}
}

func TestTunnel_oldHeartbeatDoesNotAffectNewConnection(t *testing.T) {
	// On one processor a new heartbeat often has to wait until the worker has reconnected.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))

	// The scheduler decides in each round whether the heartbeat or the reconnect comes first.
	const rounds = 200
	for range rounds {
		synctest.Test(t, func(t *testing.T) {
			config := heartbeatConfig()
			sock := newHeartbeatSocket()
			conn := serveTunnel(config, sock, make(chan cemi.Message))
			defer conn.Close()

			// The heartbeat and the disconnect request are due at the same time.
			time.Sleep(config.HeartbeatInterval)
			sock.inbound <- &knxnet.DiscReq{Channel: firstChannel}
			// The first heartbeat of the new connection is not due yet.
			time.Sleep(config.HeartbeatInterval / 2)
			synctest.Wait()

			if connections := len(sock.connections); connections != 1 {
				t.Errorf("expected one reconnect, got %d", connections)
			}
			for range len(sock.heartbeats) {
				if channel := <-sock.heartbeats; channel != firstChannel {
					t.Errorf("the heartbeat of channel %d asked for the state of channel %d", firstChannel, channel)
				}
			}
		})
		if t.Failed() {
			return
		}
	}
}

func TestTunnel_sendDuringReconnectHasNoRace(t *testing.T) {
	config := heartbeatConfig()
	// Send does not wait for an acknowledgement over TCP.
	config.UseTCP = true

	const rounds = 10
	for range rounds {
		sock := newHeartbeatSocket()
		conn := serveTunnel(config, sock, make(chan cemi.Message))
		t.Cleanup(conn.Close)

		sock.inbound <- &knxnet.DiscReq{Channel: firstChannel}
		// Waiting for the reconnect first would order it before Send and hide the race.
		if err := conn.Send(&cemi.UnsupportedMessage{}); err != nil {
			t.Error(err)
		}

		receive(t, sock.connections)
		sock.inbound <- groupIndication(secondChannel, 0)
		receive(t, conn.Inbound())
		conn.Close()
	}
}

func TestTunnelClose_duringReconnectHasNoRace(t *testing.T) {
	// The race detector finds the race of the channel number only in a few of the rounds.
	const rounds = 300
	for range rounds {
		sock := newHeartbeatSocket()
		conn := serveTunnel(heartbeatConfig(), sock, make(chan cemi.Message))
		t.Cleanup(conn.Close)

		sock.inbound <- &knxnet.DiscReq{Channel: firstChannel}
		awaitFilled(t, sock.connections, "the tunnel does not reconnect")
		conn.Close()
	}
}

// A tunnelRequestSocket also records the tunnel requests and leaves them unanswered.
type tunnelRequestSocket struct {
	*heartbeatSocket
	tunnelRequests chan *knxnet.TunnelReq
}

func (sock *tunnelRequestSocket) Send(request knxnet.ServicePackable) error {
	if request, ok := request.(*knxnet.TunnelReq); ok {
		sock.tunnelRequests <- request
	}
	return sock.heartbeatSocket.Send(request)
}

func TestTunnel_sendKeepsChannelAndSequenceNumberTogether(t *testing.T) {
	config := heartbeatConfig()
	config.ResponseTimeout = 200 * time.Millisecond
	sock := &tunnelRequestSocket{newHeartbeatSocket(), make(chan *knxnet.TunnelReq, 10)}
	conn := serveTunnel(config, sock, make(chan cemi.Message))
	t.Cleanup(conn.Close)
	var senders sync.WaitGroup
	send := func() { _ = conn.Send(&cemi.UnsupportedMessage{}) }

	// An acknowledged request makes the next sequence number differ from that of a new connection.
	senders.Go(func() {
		if err := conn.Send(&cemi.UnsupportedMessage{}); err != nil {
			t.Error(err)
		}
	})
	receive(t, sock.tunnelRequests)
	sock.inbound <- &knxnet.TunnelRes{Channel: firstChannel, SeqNumber: 0}
	senders.Wait()

	// The second of these requests has to wait until the first one has timed out. The reconnect happens
	// in between.
	senders.Go(send)
	request := receive(t, sock.tunnelRequests)
	if request.Channel != firstChannel || request.SeqNumber != 1 {
		t.Errorf("expected channel %d with sequence number 1 before the reconnect, got channel %d with %d",
			firstChannel, request.Channel, request.SeqNumber)
	}
	senders.Go(send)
	time.Sleep(config.ResponseTimeout / 4)
	sock.inbound <- &knxnet.DiscReq{Channel: firstChannel}
	senders.Wait()

	receive(t, sock.connections)
	sock.inbound <- groupIndication(secondChannel, 0)
	receive(t, conn.Inbound())
	for range len(sock.tunnelRequests) {
		request := <-sock.tunnelRequests
		if request.Channel == secondChannel && request.SeqNumber != 0 {
			t.Errorf("the first request on the new channel has the old sequence number %d", request.SeqNumber)
		}
	}

	// The waiting request may have used the old channel, so that only this one is sure to use the new one.
	senders.Go(send)
	request = receive(t, sock.tunnelRequests)
	if request.Channel != secondChannel || request.SeqNumber != 0 {
		t.Errorf("expected channel %d with sequence number 0 after the reconnect, got channel %d with %d",
			secondChannel, request.Channel, request.SeqNumber)
	}
	senders.Wait()
}
