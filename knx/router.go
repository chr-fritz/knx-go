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
	// Up to the same number of older messages is kept while they still have to be sent again.
	// Beyond that the oldest one is given up with a warning.
	RetainCount uint
	// Specifies the interface used to send and receive KNXnet/IP packets. If the interface
	// is nil, the system chooses one. Set it on a computer with several networks, because the
	// system may choose the wrong one.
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
	postSendPause time.Duration
	pause         sendPause

	// retainMu guards the fields below. Unlike sendMu it is never held during a pause, because the
	// worker needs it.
	retainMu         sync.Mutex
	retainer         *list.List
	resending        bool
	sending          bool
	lostWhileSending uint16
}

// A retainedTelegram holds the state of its resend itself, so that the order of sending is also the
// order of resending.
type retainedTelegram struct {
	message cemi.Message
	waiting bool
	failed  bool
}

// resendLost returns without waiting until the last count messages are sent again.
func (router *Router) resendLost(count uint16) {
	router.retainMu.Lock()
	defer router.retainMu.Unlock()

	// Only the result of Send tells whether its telegram is one of the last messages.
	if router.sending {
		router.lostWhileSending = max(router.lostWhileSending, count)
		return
	}
	router.requestResend(count)
}

// requestResend picks the last count messages, and those whose resend has failed. It needs retainMu.
func (router *Router) requestResend(count uint16) {
	if count == 0 {
		return
	}

	remaining := int(count)
	for element := router.retainer.Back(); element != nil; element = element.Prev() {
		telegram := element.Value.(*retainedTelegram)
		if remaining > 0 || telegram.failed {
			telegram.waiting = true
		}
		remaining--
	}
	if !router.resending {
		router.resending = true
		go router.serveResends()
	}
}

func (router *Router) serveResends() {
	logger := cmp.Or(router.config.Logger, discardLogger)
	for {
		found, err := router.resendNext()
		if !found || errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			logger.Warn("resending a telegram failed", "reason", err)
		}
	}
}

// resendNext picks the telegram after the pause, because an older one may be requested until then.
func (router *Router) resendNext() (found bool, err error) {
	router.sendMu.Lock()
	defer router.sendMu.Unlock()

	if err := router.pause.wait(); err != nil {
		return false, err
	}

	telegram := router.nextLost()
	if telegram == nil {
		return false, nil
	}
	err = router.transmit(telegram.message)
	router.endResend(telegram, err)
	return true, err
}

// nextLost returns nil if no telegram waits. The worker has to end then.
func (router *Router) nextLost() *retainedTelegram {
	router.retainMu.Lock()
	defer router.retainMu.Unlock()

	for element := router.retainer.Front(); element != nil; element = element.Next() {
		telegram := element.Value.(*retainedTelegram)
		if telegram.waiting {
			telegram.waiting, telegram.failed = false, false
			return telegram
		}
	}
	router.resending = false
	return nil
}

func (router *Router) endResend(telegram *retainedTelegram, err error) {
	router.retainMu.Lock()
	defer router.retainMu.Unlock()

	telegram.failed = err != nil
	// Gives up none, because only Send adds telegrams.
	router.trimRetained()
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

// A sendPause holds back the senders without blocking the worker of the router, which has to keep
// receiving. Its zero value is no pause.
type sendPause struct {
	mu     sync.Mutex
	end    time.Time
	closed chan struct{}
}

// extend never shortens the pause, because each device that requested one needs its full time.
func (pause *sendPause) extend(duration time.Duration) {
	end := time.Now().Add(duration)

	pause.mu.Lock()
	defer pause.mu.Unlock()

	if end.After(pause.end) {
		pause.end = end
	}
}

func (pause *sendPause) remaining() time.Duration {
	pause.mu.Lock()
	defer pause.mu.Unlock()

	return time.Until(pause.end)
}

// wait returns an error if the pause is aborted. It checks the end again after each wait, because
// the pause may have been extended in the meantime.
func (pause *sendPause) wait() error {
	for remaining := pause.remaining(); remaining > 0; remaining = pause.remaining() {
		select {
		case <-time.After(remaining):
		case <-pause.aborted():
			return net.ErrClosed
		}
	}
	return nil
}

// abort must be called only once.
func (pause *sendPause) abort() {
	close(pause.aborted())
}

func (pause *sendPause) aborted() chan struct{} {
	pause.mu.Lock()
	defer pause.mu.Unlock()

	if pause.closed == nil {
		pause.closed = make(chan struct{})
	}
	return pause.closed
}

// serve listens for incoming routing-related packets.
func (router *Router) serve() {
	logger := cmp.Or(router.config.Logger, discardLogger)
	logger.Debug("router worker started")
	defer logger.Debug("router worker exited")

	defer close(router.inbound)
	defer router.pause.abort()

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
			waitTime := msg.WaitTime + trandom
			router.pause.extend(waitTime)
			logger.Debug("sending paused", "duration", waitTime)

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

// Send transmits a packet. It first waits for the end of the pause after the previous packet and of
// each pause that a busy KNXnet/IP router has requested, which can be up to 65.535 s long plus a
// random addition of up to 50 ms. It returns an error if the underlying Socket closes its inbound
// channel in the meantime.
func (router *Router) Send(data cemi.Message) error {
	if data == nil {
		return errors.New("nil-pointers are not sendable")
	}

	givenUp, err := router.sendAfterPause(data)
	// Logged without a lock, so that a slow logger stops neither receiving nor other senders.
	for range givenUp {
		cmp.Or(router.config.Logger, discardLogger).Warn("too many telegrams wait for their resend, giving up the oldest",
			"limit", router.config.RetainCount)
	}
	return err
}

// sendAfterPause also returns how many telegrams were given up that still had to be sent again.
func (router *Router) sendAfterPause(data cemi.Message) (givenUp int, err error) {
	// Held during the pause too, so that only one sender goes on when it ends.
	router.sendMu.Lock()
	defer router.sendMu.Unlock()

	if err := router.pause.wait(); err != nil {
		return 0, err
	}

	router.beginSend()
	err = router.transmit(data)
	return router.endSend(data, err), err
}

func (router *Router) beginSend() {
	router.retainMu.Lock()
	defer router.retainMu.Unlock()

	router.sending = true
}

func (router *Router) endSend(data cemi.Message, err error) (givenUp int) {
	router.retainMu.Lock()
	defer router.retainMu.Unlock()

	if err == nil {
		givenUp = router.retain(data)
	}
	router.requestResend(router.lostWhileSending)
	router.sending, router.lostWhileSending = false, 0
	return givenUp
}

// transmit needs sendMu, so that the pause after sending starts before the next telegram is sent.
func (router *Router) transmit(data cemi.Message) error {
	err := router.sock.Send(&knxnet.RoutingInd{Payload: data})
	if err == nil {
		router.pause.extend(router.postSendPause)
	}
	return err
}

// retain stores the message for potential resending. It needs retainMu.
func (router *Router) retain(data cemi.Message) (givenUp int) {
	// TODO: Ensure that the retained value is independent from the parameter, i.e. not modified
	//       when the user changes a member of data.
	router.retainer.PushBack(&retainedTelegram{message: data})
	return router.trimRetained()
}

// trimRetained keeps the last RetainCount telegrams. Of the older ones it keeps those that still
// have to be sent again, but not more than RetainCount, so that failing resends cannot pile up. It
// returns how many of these it has given up.
func (router *Router) trimRetained() (givenUp int) {
	recent, older := router.config.RetainCount, router.config.RetainCount
	for element := router.retainer.Back(); element != nil; {
		telegram, previous := element.Value.(*retainedTelegram), element.Prev()
		due := telegram.waiting || telegram.failed
		switch {
		case recent > 0:
			recent--
		case due && older > 0:
			older--
		default:
			if due {
				givenUp++
			}
			router.retainer.Remove(element)
		}
		element = previous
	}
	return givenUp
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
