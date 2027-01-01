// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package knx

import (
	"cmp"
	"container/list"
	"errors"
	"log/slog"
	"math/rand"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/chr-fritz/knx-go/knx/cemi"
	"github.com/chr-fritz/knx-go/knx/knxnet"
)

// A RouterConfig determines certain properties of a Router.
type RouterConfig struct {
	// Specify how many sent messages to retain. This is important for when a router indicates that
	// it has lost some messages. If you do not expect to saturate the router, keep this low.
	RetainCount uint
	// Specifies the interface used to send and receive KNXnet/IP packets. If the interface
	// is nil, the system-assigned multicast interface is used.
	Interface *net.Interface
	// Specifies if Multicast Loopback should be enabled.
	MulticastLoopbackEnabled bool
	// Pause duration after sending. 0 means disabled.
	// According to the specification, we may choose to always pause for 20 ms // after transmitting,
	// bu we should always pause for at least 5 ms on a multicast address.
	PostSendPauseDuration time.Duration
	// Logger receives the messages of the router, nil logs nothing. A lost connection is logged as
	// a warning.
	Logger *slog.Logger
}

// DefaultRouterConfig is a good default configuration for a Router client.
var DefaultRouterConfig = RouterConfig{
	RetainCount:              32,
	MulticastLoopbackEnabled: false,
	PostSendPauseDuration:    20 * time.Millisecond,
}

// checkRouterConfig validates the given RouterConfig.
func checkRouterConfig(config RouterConfig) RouterConfig {
	if config.RetainCount == 0 {
		config.RetainCount = DefaultRouterConfig.RetainCount
	}

	return config
}

// A Router provides the means to communicate with KNXnet/IP routers in a IP multicast group.
// It supports sending and receiving CEMI-encoded frames, aswell as basic flow control.
type Router struct {
	sock          knxnet.Socket
	config        RouterConfig
	inbound       chan cemi.Message
	sendMu        sync.Mutex
	retainer      *list.List
	postSendPause time.Duration
}

// sendMultiple sends each message from the slice. Doesn't matter if one fails, all will be tried.
func (router *Router) sendMultiple(messages []cemi.Message) {
	for _, message := range messages {
		router.Send(message)
	}
}

// resendLost resends the last count messages.
func (router *Router) resendLost(count uint16) {
	router.sendMu.Lock()
	defer router.sendMu.Unlock()

	// Make sure not to overflow our retainer list.
	if int(count) > router.retainer.Len() {
		count = uint16(router.retainer.Len())
	}

	messages := make([]cemi.Message, count)

	// Retrieve the messages in reverse. This enables us to resend them in the order in which the
	// have been sent initially.
	for i := len(messages) - 1; i >= 0; i-- {
		messages[i] = router.retainer.Remove(router.retainer.Back()).(cemi.Message)
	}

	go router.sendMultiple(messages)
}

// maxWaitingTelegrams bounds the memory that an application which reads too slowly can cost.
const maxWaitingTelegrams = 1024

// An inboundQueue holds the telegrams that the application has not read yet. Only the worker of the
// router uses it, so that neither the order nor the limit depends on the scheduling of goroutines.
type inboundQueue struct {
	out     chan<- cemi.Message
	logger  *slog.Logger
	waiting []cemi.Message
	dropped int
}

// receive hands waiting telegrams to the application until the next service arrives. It returns
// false once the socket is closed.
func (queue *inboundQueue) receive(services <-chan knxnet.Service) (knxnet.Service, bool) {
	for {
		out, oldest := queue.next()
		select {
		case srv, open := <-services:
			return srv, open
		case out <- oldest:
			queue.removeOldest()
			if len(queue.waiting) == 0 {
				queue.endLoss()
			}
		}
	}
}

// next returns a nil channel if no telegram waits, because sending to it is never selected.
func (queue *inboundQueue) next() (chan<- cemi.Message, cemi.Message) {
	if len(queue.waiting) == 0 {
		return nil, nil
	}
	return queue.out, queue.waiting[0]
}

func (queue *inboundQueue) push(msg cemi.Message) {
	if len(queue.waiting) == maxWaitingTelegrams {
		queue.dropOldest()
	}
	queue.waiting = append(queue.waiting, msg)
}

func (queue *inboundQueue) dropOldest() {
	if queue.dropped == 0 {
		queue.logger.Warn("application reads too slowly, dropping the oldest telegrams",
			"limit", maxWaitingTelegrams)
	}
	queue.removeOldest()
	queue.dropped++
}

func (queue *inboundQueue) removeOldest() {
	queue.waiting = slices.Delete(queue.waiting, 0, 1)
}

// endLoss is not called as soon as there is room again, because a queue that stays close to the
// limit would then log a warning for almost every telegram.
func (queue *inboundQueue) endLoss() {
	if queue.dropped == 0 {
		return
	}
	queue.logger.Warn("dropping of telegrams ended", "dropped", queue.dropped)
	queue.dropped = 0
}

const maxWaitTime = 50 * time.Millisecond

// serve listens for incoming routing-related packets.
func (router *Router) serve() {
	logger := cmp.Or(router.config.Logger, discardLogger)
	logger.Debug("router worker started")
	defer logger.Debug("router worker exited")

	defer close(router.inbound)

	queue := inboundQueue{out: router.inbound, logger: logger}
	defer queue.endLoss()

	for {
		msg, open := queue.receive(router.sock.Inbound())
		if !open {
			return
		}

		switch msg := msg.(type) {
		case *knxnet.RoutingInd:
			queue.push(msg.Payload)

		case *knxnet.RoutingBusy:
			var trandom time.Duration
			// If Control is 0, we should add a specified random amount of time
			// to the WaitTime. Otherwise, it is not specified, we just wait WaitTime.
			if msg.Control == 0 {
				trandom = time.Duration(rand.Float64()*50) * time.Millisecond
			}

			// Inhibit sending for the given time.
			router.sendMu.Lock()

			waitTime := msg.WaitTime + trandom
			if waitTime > maxWaitTime {
				waitTime = maxWaitTime
			}

			time.AfterFunc(waitTime, router.sendMu.Unlock)

		case *knxnet.RoutingLost:
			// Resend the last msg.Count messages.
			router.resendLost(msg.Count)
		}
	}
}

// NewRouter creates a new Router that joins the given multicast group. You may pass a
// zero-initialized value as parameter config, the default values will be set up.
func NewRouter(multicastAddress string, config RouterConfig) (*Router, error) {
	config = checkRouterConfig(config)
	config.Logger = cmp.Or(config.Logger, discardLogger).With("multicastAddress", multicastAddress)

	sock, err := knxnet.ListenRouterOnInterface(
		config.Interface,
		multicastAddress,
		config.MulticastLoopbackEnabled,
		knxnet.WithLogger(config.Logger),
	)
	if err != nil {
		return nil, err
	}

	r := &Router{
		sock:          sock,
		config:        config,
		inbound:       make(chan cemi.Message),
		retainer:      list.New(),
		postSendPause: config.PostSendPauseDuration,
	}

	go r.serve()

	return r, nil
}

// Send transmits a packet.
func (router *Router) Send(data cemi.Message) (err error) {
	if data == nil {
		return errors.New("nil-pointers are not sendable")
	}

	// We lock this before doing any sending so the server goroutine can adjust the flow control.
	router.sendMu.Lock()

	defer func() {
		// This is called as a goroutine in order to not block the return of Send.
		go func() {
			if err == nil && router.postSendPause > 0 {
				time.Sleep(router.postSendPause)
			}

			router.sendMu.Unlock()
		}()
	}()

	err = router.sock.Send(&knxnet.RoutingInd{Payload: data})

	if err == nil {
		// Store this for potential resending.
		// TODO: Ensure that the retained value is independent from the parameter, i.e. not modified
		//       when the user changes a member of data.
		router.retainer.PushBack(data)

		// We don't want to keep more messages than necessary. The overhead needs to be removed.
		for uint(router.retainer.Len()) > router.config.RetainCount {
			router.retainer.Remove(router.retainer.Front())
		}
	}

	return err
}

// Inbound returns the channel which transmits incoming data. The channel will be closed when the
// underlying Socket closes its inbound channel (which happens on read errors or upon closing it).
//
// Telegrams arrive in the order in which they were received. Up to 1024 of them wait for an
// application that reads slowly. Beyond that the oldest waiting telegram is dropped. The Logger of
// the RouterConfig receives a warning when dropping starts, and one with the number of dropped
// telegrams when none waits any more or the socket closes. Telegrams that still wait when the
// socket closes are discarded.
func (router *Router) Inbound() <-chan cemi.Message {
	return router.inbound
}

// Close closes the underlying socket and terminates the Router thereby.
func (router *Router) Close() {
	router.sock.Close()
}

// GroupRouter is a Router that provides only a group communication interface.
type GroupRouter struct {
	*Router
	inbound chan GroupEvent
}

// NewGroupRouter creates a new Router for group communication.
func NewGroupRouter(multicastAddress string, config RouterConfig) (gr GroupRouter, err error) {
	gr.Router, err = NewRouter(multicastAddress, config)

	if err == nil {
		gr.inbound = make(chan GroupEvent)
		go serveGroupInbound(gr.Router.Inbound(), gr.inbound, gr.config.Logger)
	}

	return
}

// Send a group communication.
func (gr *GroupRouter) Send(event GroupEvent) error {
	return gr.Router.Send(&cemi.LDataInd{LData: buildGroupOutbound(event)})
}

// Inbound returns the channel on which group communication can be received.
// Order and limit are those of Router.Inbound.
func (gr *GroupRouter) Inbound() <-chan GroupEvent {
	return gr.inbound
}
