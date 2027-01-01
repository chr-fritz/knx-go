// Copyright 2027 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package knx

import (
	"container/list"
	"context"
	"errors"
	"log/slog"
	"net"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/chr-fritz/knx-go/knx/cemi"
	"github.com/chr-fritz/knx-go/knx/knxnet"
)

const (
	// waitingLimit repeats the documented number, so that a changed limit fails the tests.
	waitingLimit = 1024

	// overLimit loses a telegram even if the router holds one more while it hands it over.
	overLimit = waitingLimit + 2

	// longestWait is the longest time that a routing busy message can request.
	longestWait = 65535 * time.Millisecond

	// longestAddition is the upper end of the random addition for the control field 0.
	longestAddition = 50 * time.Millisecond
)

// A routerSocket has no buffer, so that a delivered service has reached the router.
type routerSocket struct {
	inbound chan knxnet.Service

	mu       sync.Mutex
	closed   bool
	refused  []int
	held     *heldSend
	attempts []int
	sends    []sentService
	changed  chan struct{}
}

// A heldSend keeps one telegram inside Send of the socket until the test releases it.
type heldSend struct {
	number  int
	reached chan struct{}
	release chan struct{}
}

var errRefused = errors.New("refused by the test")

type sentService struct {
	service knxnet.ServicePackable
	at      time.Time
}

func (sock *routerSocket) Send(srv knxnet.ServicePackable) error {
	if held := sock.takeHeld(sentService{service: srv}.number()); held != nil {
		close(held.reached)
		<-held.release
	}

	sock.mu.Lock()
	defer sock.mu.Unlock()

	if sock.closed {
		return net.ErrClosed
	}
	sent := sentService{srv, time.Now()}
	sock.attempts = append(sock.attempts, sent.number())
	if slices.Contains(sock.refused, sent.number()) {
		return errRefused
	}
	sock.sends = append(sock.sends, sent)
	close(sock.changed)
	sock.changed = make(chan struct{})
	return nil
}

// number returns -1 for a service without a numbered telegram.
func (sent sentService) number() int {
	if ind, ok := sent.service.(*knxnet.RoutingInd); ok {
		if telegram, ok := ind.Payload.(*cemi.LDataInd); ok {
			return int(telegram.Destination)
		}
	}
	return -1
}

// attemptsOf also counts the sends that the socket has refused.
func (sock *routerSocket) attemptsOf(number int) int {
	sock.mu.Lock()
	defer sock.mu.Unlock()

	return len(slices.DeleteFunc(slices.Clone(sock.attempts), func(attempt int) bool { return attempt != number }))
}

// refuse lets sending of exactly these telegrams fail from now on.
func (sock *routerSocket) refuse(numbers ...int) {
	sock.mu.Lock()
	defer sock.mu.Unlock()

	sock.refused = numbers
}

// hold keeps the next send of the telegram inside the socket. The returned function releases it.
func (sock *routerSocket) hold(t *testing.T, number int) (reached <-chan struct{}, release func()) {
	t.Helper()

	held := &heldSend{number, make(chan struct{}), make(chan struct{})}
	sock.mu.Lock()
	defer sock.mu.Unlock()

	sock.held = held
	release = sync.OnceFunc(func() { close(held.release) })
	t.Cleanup(release)
	return held.reached, release
}

func (sock *routerSocket) takeHeld(number int) *heldSend {
	sock.mu.Lock()
	defer sock.mu.Unlock()

	if sock.held == nil || sock.held.number != number {
		return nil
	}
	held := sock.held
	sock.held = nil
	return held
}

// snapshot returns the sends and a channel that is closed once there is a further one.
func (sock *routerSocket) snapshot() ([]sentService, <-chan struct{}) {
	sock.mu.Lock()
	defer sock.mu.Unlock()

	return slices.Clone(sock.sends), sock.changed
}

func (sock *routerSocket) awaitSent(t *testing.T, count int) []sentService {
	t.Helper()

	timeout := time.After(logTimeout)
	for {
		sent, changed := sock.snapshot()
		if len(sent) >= count {
			return sent
		}

		select {
		case <-changed:
		case <-timeout:
			t.Fatalf("expected %d sends, got the telegrams %v", count, sentNumbers(sent))
		}
	}
}

func sentNumbers(sent []sentService) []int {
	var numbers []int
	for _, srv := range sent {
		numbers = append(numbers, srv.number())
	}
	return numbers
}

func (sock *routerSocket) sent() []sentService {
	sent, _ := sock.snapshot()
	return sent
}

func (sock *routerSocket) Inbound() <-chan knxnet.Service {
	return sock.inbound
}

func (sock *routerSocket) Close() error {
	sock.mu.Lock()
	defer sock.mu.Unlock()

	if !sock.closed {
		sock.closed = true
		close(sock.inbound)
	}
	return nil
}

func (sock *routerSocket) LocalAddr() net.Addr {
	return &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
}

func (sock *routerSocket) deliver(t *testing.T, srv knxnet.Service) {
	t.Helper()

	select {
	case sock.inbound <- srv:
	case <-time.After(logTimeout):
		t.Fatal("the router has stopped receiving")
	}
}

// deliverTelegrams numbers the telegrams from first on and returns the number after the last one.
func (sock *routerSocket) deliverTelegrams(t *testing.T, first, count int) int {
	t.Helper()

	for number := first; number < first+count; number++ {
		sock.deliver(t, numberedTelegram(number))
	}
	synctest.Wait()
	return first + count
}

// numberedTelegram carries its number as destination, the payload stays recognisable in a log.
func numberedTelegram(number int) *knxnet.RoutingInd {
	telegram := groupTelegram()
	telegram.Destination = uint16(number)
	return &knxnet.RoutingInd{Payload: &cemi.LDataInd{LData: telegram}}
}

func telegramNumber(t *testing.T, msg cemi.Message) int {
	t.Helper()

	ind, ok := msg.(*cemi.LDataInd)
	if !ok {
		t.Fatalf("unexpected message type %T", msg)
	}
	return int(ind.Destination)
}

// startRouter preferably runs in a synctest bubble, which also fails the test if a worker never ends.
func startRouter(t *testing.T, config RouterConfig) (*Router, *routerSocket) {
	t.Helper()

	sock := &routerSocket{inbound: make(chan knxnet.Service), changed: make(chan struct{})}
	router := &Router{
		sock:          sock,
		config:        checkRouterConfig(config),
		inbound:       make(chan cemi.Message),
		retainer:      list.New(),
		postSendPause: config.PostSendPauseDuration,
	}
	go router.serve()
	t.Cleanup(router.Close)
	return router, sock
}

func readTelegrams(t *testing.T, router *Router, count int) []int {
	t.Helper()

	var numbers []int
	for range count {
		numbers = append(numbers, telegramNumber(t, receive(t, router.Inbound())))
	}
	synctest.Wait()
	return numbers
}

// readWaiting reads until the router has nothing more to hand over.
func readWaiting(t *testing.T, router *Router) []int {
	t.Helper()

	var numbers []int
	for {
		synctest.Wait()
		select {
		case msg, open := <-router.Inbound():
			if !open {
				t.Fatal("the channel is closed")
			}
			numbers = append(numbers, telegramNumber(t, msg))
		default:
			return numbers
		}
	}
}

func numbersBetween(first, end int) []int {
	numbers := make([]int, 0, end-first)
	for number := first; number < end; number++ {
		numbers = append(numbers, number)
	}
	return numbers
}

func assertInOrder(t *testing.T, got []int, count int) {
	t.Helper()

	if len(got) != count {
		t.Fatalf("expected %d telegrams, got %d", count, len(got))
	}
	for want, number := range got {
		if number != want {
			t.Fatalf("expected telegram %d at its position, got telegram %d", want, number)
		}
	}
}

// assertNewestKept accepts one older telegram, which the router held when the others were dropped.
func assertNewestKept(t *testing.T, got []int, sent int) {
	t.Helper()

	held := len(got) - waitingLimit
	if held < 0 || held > 1 {
		t.Fatalf("expected %d of %d telegrams and at most one more, got %d", waitingLimit, sent, len(got))
	}
	oldestKept := sent - waitingLimit
	if !slices.Equal(got[held:], numbersBetween(oldestKept, sent)) {
		t.Fatalf("expected the telegrams from %d to %d in order, got: %v", oldestKept, sent-1, got)
	}
	if held == 1 && got[0] >= oldestKept {
		t.Fatalf("expected an older telegram before %d, got %d", oldestKept, got[0])
	}
}

func TestRouter_keepsOrderOfArrival(t *testing.T) {
	tests := []struct {
		name string
		read func(t *testing.T, router *Router, sock *routerSocket) []int
	}{
		{"application reads later", func(t *testing.T, router *Router, sock *routerSocket) []int {
			sock.deliverTelegrams(t, 0, waitingLimit)
			return readWaiting(t, router)
		}},
		{"application reads slowly", func(t *testing.T, router *Router, sock *routerSocket) []int {
			var got []int
			const burst = 4
			for first := 0; first < waitingLimit; first += burst {
				sock.deliverTelegrams(t, first, burst)
				got = append(got, readTelegrams(t, router, 1)...)
			}
			return append(got, readWaiting(t, router)...)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				rec := newLogRecorder()
				router, sock := startRouter(t, RouterConfig{Logger: rec.logger()})

				got := tt.read(t, router, sock)

				assertInOrder(t, got, waitingLimit)
				assertLevels(t, aboveDebug(rec.records(t)))
			})
		})
	}
}

func TestRouter_dropsOldestBeyondLimit(t *testing.T) {
	defaultLog := recordDefaultLog(t)
	synctest.Test(t, func(t *testing.T) {
		router, sock := startRouter(t, RouterConfig{})

		const sent = waitingLimit + 100
		sock.deliverTelegrams(t, 0, sent)

		assertNewestKept(t, readWaiting(t, router), sent)
	})
	if text := defaultLog.text(); text != "" {
		t.Errorf("unexpected output on the default logger:\n%s", text)
	}
}

// bubbleGoroutines leaves out the goroutines of earlier tests, which runtime.NumGoroutine counts
// while they are still ending.
func bubbleGoroutines(t *testing.T) int {
	t.Helper()

	own, _, _ := strings.Cut(goroutineStacks(false), "\n")
	_, bubble, found := strings.Cut(own, "synctest bubble ")
	if !found {
		t.Fatalf("no synctest bubble in %q", own)
	}
	return strings.Count(goroutineStacks(true), "synctest bubble "+bubble)
}

func goroutineStacks(all bool) string {
	buffer := make([]byte, 1<<20)
	return string(buffer[:runtime.Stack(buffer, all)])
}

func TestRouter_startsNoGoroutinePerTelegram(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, sock := startRouter(t, RouterConfig{})

		// The first telegram may start a worker that serves all others.
		next := sock.deliverTelegrams(t, 0, 1)
		before := bubbleGoroutines(t)
		sock.deliverTelegrams(t, next, 100)

		if after := bubbleGoroutines(t); after > before {
			t.Errorf("expected at most %d goroutines, got %d", before, after)
		}
	})
}

func TestRouter_warnsAtStartAndEndOfLoss(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := newLogRecorder()
		router, sock := startRouter(t, RouterConfig{Logger: rec.logger()})

		sent := sock.deliverTelegrams(t, 0, overLimit)
		started := aboveDebug(rec.records(t))
		assertLevels(t, started, slog.LevelWarn)
		started[0].assertField(t, "limit", waitingLimit)

		// The loss goes on while telegrams wait, even if there is room for some time.
		const room = waitingLimit / 2
		read := len(readTelegrams(t, router, room))
		sent = sock.deliverTelegrams(t, sent, room+10)
		assertLevels(t, aboveDebug(rec.records(t)), slog.LevelWarn)

		read += len(readWaiting(t, router))
		messages := aboveDebug(rec.records(t))
		assertLevels(t, messages, slog.LevelWarn, slog.LevelWarn)
		messages[1].assertField(t, "dropped", sent-read)
		assertNoTelegramContents(t, rec.text())
	})
}

func TestRouter_warnsAboutEachLoss(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := newLogRecorder()
		router, sock := startRouter(t, RouterConfig{Logger: rec.logger()})

		var wantLevels []slog.Level
		for _, sent := range []int{overLimit + 20, overLimit} {
			sock.deliverTelegrams(t, 0, sent)
			read := len(readWaiting(t, router))

			wantLevels = append(wantLevels, slog.LevelWarn, slog.LevelWarn)
			messages := aboveDebug(rec.records(t))
			assertLevels(t, messages, wantLevels...)
			started, ended := messages[len(messages)-2], messages[len(messages)-1]
			started.assertField(t, "limit", waitingLimit)
			ended.assertField(t, "dropped", sent-read)
		}
	})
}

func TestRouter_endsLossWhenSocketCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := newLogRecorder()
		router, sock := startRouter(t, RouterConfig{Logger: rec.logger()})
		sent := sock.deliverTelegrams(t, 0, overLimit)

		router.Close()
		// Nobody reads until every worker has ended or waits forever.
		synctest.Wait()
		awaitClosed(t, router.Inbound())

		messages := aboveDebug(rec.records(t))
		assertLevels(t, messages, slog.LevelWarn, slog.LevelWarn)
		dropped, _ := messages[1]["dropped"].(float64)
		if beyond := sent - waitingLimit; int(dropped) != beyond && int(dropped) != beyond-1 {
			t.Errorf("expected %d dropped telegrams or one less, got: %v", beyond, messages[1])
		}
	})
}

// busyFor requests a pause without the random addition.
func busyFor(wait time.Duration) *knxnet.RoutingBusy {
	return &knxnet.RoutingBusy{WaitTime: wait, Control: 1}
}

// sendTelegram returns the channel for the result, so that a test can go on while Send waits.
func sendTelegram(router *Router, number int) <-chan error {
	result := make(chan error, 1)
	go func() { result <- router.Send(numberedTelegram(number).Payload) }()
	return result
}

func sendNow(t *testing.T, router *Router, number int) {
	t.Helper()

	if err := receive(t, sendTelegram(router, number)); err != nil {
		t.Fatal(err)
	}
}

func assertSentBetween(t *testing.T, sent sentService, start time.Time, earliest, latest time.Duration) {
	t.Helper()

	if after := sent.at.Sub(start); after < earliest || after > latest {
		t.Errorf("expected a send between %v and %v, got one after %v", earliest, latest, after)
	}
}

// The tests of a pause in a synctest bubble use one sender at a time: a second one may wait for a
// mutex, which stops the clock of the bubble.

func TestRouter_sendsNothingDuringPause(t *testing.T) {
	send := func(_ *testing.T, router *Router, _ *routerSocket) { sendTelegram(router, 1) }
	resend := func(t *testing.T, _ *Router, sock *routerSocket) { sock.deliver(t, &knxnet.RoutingLost{Count: 1}) }
	tests := []struct {
		name    string
		busy    knxnet.RoutingBusy
		trigger func(t *testing.T, router *Router, sock *routerSocket)
		latest  time.Duration
	}{
		{"send", knxnet.RoutingBusy{WaitTime: longestWait, Control: 1}, send, longestWait},
		{"send with random addition", knxnet.RoutingBusy{WaitTime: longestWait}, send, longestWait + longestAddition},
		{"resend", knxnet.RoutingBusy{WaitTime: longestWait, Control: 1}, resend, longestWait},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				router, sock := startRouter(t, RouterConfig{})
				sendNow(t, router, 0)
				synctest.Wait()

				start := time.Now()
				sock.deliver(t, &tt.busy)
				time.Sleep(longestWait - time.Millisecond)
				tt.trigger(t, router, sock)
				time.Sleep(longestWait)

				sent := sock.sent()
				if len(sent) != 2 {
					t.Fatalf("expected a send before and one after the pause, got %d", len(sent))
				}
				assertSentBetween(t, sent[1], start, longestWait, tt.latest)
			})
		})
	}
}

func TestRouter_addsRandomTimeForControlZero(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		router, sock := startRouter(t, RouterConfig{})

		// So many equal additions in a row do not happen by chance.
		const rounds = 20
		var additions []time.Duration
		for round := range rounds {
			requestedEnd := time.Now().Add(time.Second)
			sock.deliver(t, &knxnet.RoutingBusy{WaitTime: time.Second})
			time.Sleep(time.Second - time.Millisecond)
			sendTelegram(router, round)
			time.Sleep(time.Second)

			sent := sock.sent()
			if len(sent) != round+1 {
				t.Fatalf("expected %d sends, got %d", round+1, len(sent))
			}
			additions = append(additions, sent[round].at.Sub(requestedEnd))
		}

		shortest, longest := slices.Min(additions), slices.Max(additions)
		if shortest < 0 || longest > longestAddition || shortest == longest {
			t.Errorf("expected different additions between 0 and %v, got: %v", longestAddition, additions)
		}
	})
}

func TestRouter_pausesUntilLatestRequestedEnd(t *testing.T) {
	const secondBusyAt = time.Second
	tests := []struct {
		name          string
		first, second time.Duration
		sendAt        time.Duration
		end           time.Duration
	}{
		{"second request ends earlier", 10 * time.Second, 2 * time.Second, 5 * time.Second, 10 * time.Second},
		{"second request ends later", 2 * time.Second, 5 * time.Second, 3 * time.Second, 6 * time.Second},
		{"second request while Send waits", 3 * time.Second, 5 * time.Second, secondBusyAt / 2, 6 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				router, sock := startRouter(t, RouterConfig{})

				start := time.Now()
				sock.deliver(t, busyFor(tt.first))
				time.AfterFunc(tt.sendAt, func() { _ = router.Send(numberedTelegram(0).Payload) })
				time.Sleep(secondBusyAt)
				sock.deliver(t, busyFor(tt.second))
				time.Sleep(time.Minute)

				sent := sock.sent()
				if len(sent) != 1 {
					t.Fatalf("expected one send, got %d", len(sent))
				}
				assertSentBetween(t, sent[0], start, tt.end, tt.end)
			})
		})
	}
}

// The clock of a synctest bubble would stand still while the worker of the router waits for a mutex,
// so that this test could not fail there.
func TestRouter_keepsReceivingDuringPause(t *testing.T) {
	tests := []struct {
		name     string
		services []knxnet.Service
	}{
		{"busy after sending", []knxnet.Service{busyFor(longestWait)}},
		{"second busy", []knxnet.Service{busyFor(longestWait), busyFor(longestWait)}},
		{"lost after sending", []knxnet.Service{&knxnet.RoutingLost{Count: 1}}},
		{"lost while busy", []knxnet.Service{busyFor(longestWait), &knxnet.RoutingLost{Count: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			router, sock := startRouter(t, RouterConfig{PostSendPauseDuration: time.Hour})
			sendNow(t, router, 0)

			for _, srv := range tt.services {
				sock.deliver(t, srv)
			}
			sock.deliver(t, numberedTelegram(1))

			if got := telegramNumber(t, receive(t, router.Inbound())); got != 1 {
				t.Errorf("expected telegram 1, got telegram %d", got)
			}
		})
	}
}

// Real time, because the second of two consecutive sends may wait for a mutex.
func TestRouter_keepsPauseAfterSendingBesideBusy(t *testing.T) {
	const (
		afterSending = 50 * time.Millisecond
		busy         = 500 * time.Millisecond
	)
	router, sock := startRouter(t, RouterConfig{PostSendPauseDuration: afterSending})

	sendNow(t, router, 0)
	sendNow(t, router, 1)
	busyAt := time.Now()
	sock.deliver(t, busyFor(busy))
	// The router takes the next service only after it has handled the previous one.
	sock.deliver(t, numberedTelegram(0))
	sendNow(t, router, 2)

	sent := sock.sent()
	if len(sent) != 3 {
		t.Fatalf("expected 3 sends, got %d", len(sent))
	}
	if distance := sent[1].at.Sub(sent[0].at); distance < afterSending {
		t.Errorf("expected at least %v between two sends, got %v", afterSending, distance)
	}
	if pause := sent[2].at.Sub(busyAt); pause < busy {
		t.Errorf("expected no send within %v after the busy message, got one after %v", busy, pause)
	}
}

func TestRouter_closedSocketEndsWaitOfSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		router, sock := startRouter(t, RouterConfig{})
		sock.deliver(t, busyFor(longestWait))
		time.Sleep(time.Second)
		result := sendTelegram(router, 0)
		synctest.Wait()
		if sent := sock.sent(); len(sent) != 0 {
			t.Fatal("expected Send to wait for the end of the pause")
		}

		closedAt := time.Now()
		_ = sock.Close()

		if err := receive(t, result); err == nil {
			t.Error("expected an error of Send after the socket has closed")
		}
		if waited := time.Since(closedAt); waited != 0 {
			t.Errorf("expected Send to return at once, it waited %v", waited)
		}
	})
}

// Real time, because all but one of the senders may wait for a mutex.
func TestRouter_closedSocketEndsWaitOfEverySend(t *testing.T) {
	router, sock := startRouter(t, RouterConfig{})
	sock.deliver(t, busyFor(longestWait))
	sock.deliver(t, numberedTelegram(0))
	results := []<-chan error{sendTelegram(router, 0), sendTelegram(router, 1), sendTelegram(router, 2)}

	// A router that does not wait for the end of the pause sends within this time.
	time.Sleep(500 * time.Millisecond)
	if sent := sock.sent(); len(sent) != 0 {
		t.Fatalf("expected every Send to wait for the end of the pause, %d did not", len(sent))
	}
	_ = sock.Close()

	for _, result := range results {
		if err := receive(t, result); err == nil {
			t.Error("expected an error of Send after the socket has closed")
		}
	}
}

func TestRouter_logsPauseAsDebug(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := newLogRecorder()
		_, sock := startRouter(t, RouterConfig{Logger: rec.logger()})

		sock.deliver(t, busyFor(longestWait))
		synctest.Wait()

		records := rec.records(t)
		logged := slices.ContainsFunc(records, func(record logRecord) bool {
			return record.hasLevel(slog.LevelDebug) && record["duration"] == float64(longestWait)
		})
		if !logged {
			t.Errorf("expected a debug message with the duration %d, got: %v", longestWait, records)
		}
		assertLevels(t, aboveDebug(records))
	})
}

// sendTelegrams sends the telegrams from 0 on.
func sendTelegrams(t *testing.T, router *Router, count int) {
	t.Helper()

	for number := range count {
		sendNow(t, router, number)
	}
}

// resentAfterLost returns the telegrams that the router sends because of the routing lost message.
func resentAfterLost(t *testing.T, sock *routerSocket, count uint16) []int {
	t.Helper()

	before := len(sock.sent())
	sock.deliver(t, &knxnet.RoutingLost{Count: count})
	synctest.Wait()
	return sentNumbers(sock.sent()[before:])
}

func assertTelegrams(t *testing.T, step string, got []int, want ...int) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Fatalf("%s: expected the telegrams %v, got %v", step, want, got)
	}
}

func TestRouter_keepsTelegramAfterFailedResend(t *testing.T) {
	const sent = 5
	tests := []struct {
		name    string
		retain  uint
		lost    uint16
		refused []int
		partly  []int
		all     []int
	}{
		{"first one fails", 32, 3, []int{2}, []int{3, 4}, []int{2, 3, 4}},
		{"one in between fails", 32, 3, []int{3}, []int{2, 4}, []int{2, 3, 4}},
		{"all fail", 32, 3, []int{2, 3, 4}, nil, []int{2, 3, 4}},
		{"more lost than sent", 32, 65535, []int{1}, []int{0, 2, 3, 4}, []int{0, 1, 2, 3, 4}},
		{"more lost than retained", 3, 4, []int{3}, []int{2, 4}, []int{2, 3, 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				router, sock := startRouter(t, RouterConfig{RetainCount: tt.retain})
				sendTelegrams(t, router, sent)

				sock.refuse(tt.refused...)
				assertTelegrams(t, "failing resend", resentAfterLost(t, sock, tt.lost), tt.partly...)

				sock.refuse()
				assertTelegrams(t, "next resend", resentAfterLost(t, sock, tt.lost), tt.all...)

				sendNow(t, router, sent)
				assertTelegrams(t, "resend after a new telegram", resentAfterLost(t, sock, 2), sent-1, sent)
			})
		})
	}
}

func TestRouter_warnsAboutFailedResend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := newLogRecorder()
		router, sock := startRouter(t, RouterConfig{Logger: rec.logger()})
		sendTelegrams(t, router, 3)

		sock.refuse(0, 2)
		resentAfterLost(t, sock, 3)

		messages := aboveDebug(rec.records(t))
		assertLevels(t, messages, slog.LevelWarn, slog.LevelWarn)
		for _, message := range messages {
			message.assertReason(t, errRefused.Error())
		}

		sock.refuse()
		sock.deliver(t, busyFor(longestWait))
		resentAfterLost(t, sock, 3)
		_ = sock.Close()
		synctest.Wait()

		if further := aboveDebug(rec.records(t))[len(messages):]; len(further) != 0 {
			t.Errorf("expected no warning about a resend that the closed socket ends, got: %v", further)
		}
		assertNoTelegramContents(t, rec.text())
	})
}

func TestRouter_resendsOnceForLostMessagesDuringPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const afterSending = time.Second
		router, sock := startRouter(t, RouterConfig{PostSendPauseDuration: afterSending})
		sendTelegrams(t, router, 5)
		synctest.Wait()

		busyAt := time.Now()
		sock.deliver(t, busyFor(longestWait))
		before := bubbleGoroutines(t)
		const lostMessages = 100
		for i := range lostMessages {
			sock.deliver(t, &knxnet.RoutingLost{Count: []uint16{1, 3, 2}[i%3]})
		}
		// Checked before the clock of the bubble is needed, which waiting for a mutex would stop.
		if started := bubbleGoroutines(t) - before; started > lostMessages/2 {
			t.Fatalf("expected a bounded number of goroutines, %d lost messages started %d", lostMessages, started)
		}
		time.Sleep(2 * longestWait)

		resent := sock.sent()[5:]
		assertTelegrams(t, "resend after the pause", sentNumbers(resent), 2, 3, 4)
		earliest := busyAt.Add(longestWait)
		for _, srv := range resent {
			if srv.at.Before(earliest) {
				t.Errorf("telegram %d was sent %v too early", srv.number(), earliest.Sub(srv.at))
			}
			earliest = srv.at.Add(afterSending)
		}
	})
}

// Real time, because the resend may wait for a mutex that the waiting Send holds.
func TestRouter_resendsOnlyTelegramsSentBeforeLost(t *testing.T) {
	router, sock := startRouter(t, RouterConfig{})
	sendTelegrams(t, router, 3)
	sock.deliver(t, busyFor(2*time.Second))
	sock.deliver(t, numberedTelegram(0))

	const waiting = 3
	result := sendTelegram(router, waiting)
	// Only lets Send come first, a correct router passes in either order.
	time.Sleep(100 * time.Millisecond)
	sock.deliver(t, &knxnet.RoutingLost{Count: 2})
	if err := receive(t, result); err != nil {
		t.Fatal(err)
	}

	afterPause := sentNumbers(sock.awaitSent(t, 6)[3:])
	resent := slices.DeleteFunc(slices.Clone(afterPause), func(number int) bool { return number == waiting })
	if !slices.Equal(resent, []int{1, 2}) || len(afterPause) != 3 {
		t.Errorf("expected telegram %d once and the telegrams 1 and 2 again, got %v", waiting, afterPause)
	}
}

// Real time, because the resend may wait for a mutex that the waiting Send holds.
func TestRouter_resendsTelegramsOfEveryLostMessage(t *testing.T) {
	tests := []struct {
		name   string
		retain uint
	}{
		{"both retained", 32},
		{"newer telegram replaces the older one", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			const older, newer = 3, 4
			config := RouterConfig{RetainCount: tt.retain, PostSendPauseDuration: 100 * time.Millisecond}
			router, sock := startRouter(t, config)
			sendTelegrams(t, router, newer)

			const pause = time.Second
			busyAt := time.Now()
			sock.deliver(t, busyFor(pause))
			sock.deliver(t, numberedTelegram(0))
			result := sendTelegram(router, newer)
			awaitParked(t)
			sock.deliver(t, &knxnet.RoutingLost{Count: 1})
			awaitParked(t)
			if time.Since(busyAt) >= pause {
				t.Fatal("this computer is too slow for the pause of the test")
			}
			if err := receive(t, result); err != nil {
				t.Fatal(err)
			}
			sock.deliver(t, &knxnet.RoutingLost{Count: 1})

			// The order of the waiting Send and the waiting resend is open.
			got := slices.Sorted(slices.Values(sentNumbers(sock.awaitSent(t, newer+3)[newer:])))
			assertTelegrams(t, "sends and resends, sorted", got, older, newer, newer)
		})
	}
}

// awaitParked returns once no goroutine of a router or a sender runs. Each of them then waits for a
// pause, a mutex or a channel. Unlike synctest.Wait it works where a goroutine waits for a mutex.
func awaitParked(t *testing.T) {
	t.Helper()

	for deadline := time.Now().Add(logTimeout); routerIsActive(); runtime.Gosched() {
		if time.Now().After(deadline) {
			t.Fatal("the router does not come to rest")
		}
	}
}

func routerIsActive() bool {
	for stack := range strings.SplitSeq(goroutineStacks(true), "\n\n") {
		header, calls, _ := strings.Cut(stack, "\n")
		// The calls of a goroutine that runs on another thread are unknown, it may be one of the router.
		suspect := strings.Contains(calls, "stack unavailable") ||
			strings.Contains(calls, "knx.(*Router).") || strings.Contains(calls, "knx.sendTelegram.")
		if suspect && !isParked(header) {
			return true
		}
	}
	return false
}

// isParked knows the states that only another goroutine or a timer ends. Others, such as waiting for
// the garbage collector, interrupt a goroutine that still has something to do.
func isParked(header string) bool {
	_, state, _ := strings.Cut(header, "[")
	return slices.ContainsFunc([]string{"select", "chan ", "sync.", "sleep"}, func(parked string) bool {
		return strings.HasPrefix(state, parked)
	})
}

// loseDuringSend lets a routing lost message arrive while the socket is sending the telegram. It
// returns the telegrams that the router sends from then on and the result of that send.
func loseDuringSend(t *testing.T, router *Router, sock *routerSocket, number int, count uint16) ([]int, error) {
	t.Helper()

	before := len(sock.sent())
	reached, release := sock.hold(t, number)
	result := sendTelegram(router, number)
	awaitClosed(t, reached)
	sock.deliver(t, &knxnet.RoutingLost{Count: count})
	// The router takes the next service only after it has handled the previous one.
	sock.deliver(t, numberedTelegram(0))
	release()
	err := receive(t, result)
	synctest.Wait()
	return sentNumbers(sock.sent()[before:]), err
}

func TestRouter_countsTelegramInSocketAsSent(t *testing.T) {
	tests := []struct {
		name   string
		retain uint
		sent   int
		lost   uint16
		want   []int
	}{
		{"no earlier telegram", 32, 0, 1, []int{0, 0}},
		{"instead of an earlier one", 32, 2, 1, []int{2, 2}},
		{"together with an earlier one", 32, 2, 2, []int{2, 1, 2}},
		{"only one retained", 1, 2, 1, []int{2, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				router, sock := startRouter(t, RouterConfig{RetainCount: tt.retain})
				sendTelegrams(t, router, tt.sent)

				got, err := loseDuringSend(t, router, sock, tt.sent, tt.lost)

				if err != nil {
					t.Fatal(err)
				}
				assertTelegrams(t, "send and resend", got, tt.want...)
			})
		})
	}
}

func TestRouter_ignoresTelegramThatWasNeverSent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const unsent = 2
		router, sock := startRouter(t, RouterConfig{RetainCount: unsent})
		sendTelegrams(t, router, unsent)

		sock.refuse(unsent)
		got, err := loseDuringSend(t, router, sock, unsent, 1)
		if err == nil {
			t.Fatal("expected an error of the refused send")
		}
		assertTelegrams(t, "lost during the failing send", got, unsent-1)

		sock.refuse()
		assertTelegrams(t, "lost after the failed send", resentAfterLost(t, sock, 65535), 0, 1)
		if attempts := sock.attemptsOf(unsent); attempts != 1 {
			t.Errorf("expected no resend of the telegram that was never sent, got %d attempts", attempts)
		}
	})
}

// failResendsAfterNewerSends sends the newer telegrams while the resends of all retained ones wait,
// and refuses the resends of the failing ones after that.
func failResendsAfterNewerSends(t *testing.T, router *Router, sock *routerSocket, newer, failing []int) {
	t.Helper()

	const pause = time.Second
	before := len(sock.sent())
	sock.refuse(failing...)
	busyAt := time.Now()
	sock.deliver(t, busyFor(pause))
	sock.deliver(t, numberedTelegram(0))

	// Each one waits before the next one starts, so that they go on in this order.
	var results []<-chan error
	for _, number := range newer {
		results = append(results, sendTelegram(router, number))
		awaitParked(t)
	}
	sock.deliver(t, &knxnet.RoutingLost{Count: 65535})
	awaitParked(t)
	if time.Since(busyAt) >= pause {
		t.Fatal("this computer is too slow for the pause of the test")
	}

	for _, result := range results {
		if err := receive(t, result); err != nil {
			t.Fatal(err)
		}
	}
	awaitParked(t)
	if sent := sentNumbers(sock.sent()[before:]); !slices.Equal(sent[:len(newer)], newer) {
		t.Fatalf("expected the sends of %v before any resend, got %v", newer, sent)
	}
	sock.refuse()
}

// resentWithoutPause is resentAfterLost for a test outside a synctest bubble.
func resentWithoutPause(t *testing.T, sock *routerSocket, count uint16) []int {
	t.Helper()

	before := len(sock.sent())
	sock.deliver(t, &knxnet.RoutingLost{Count: count})
	awaitParked(t)
	return sentNumbers(sock.sent()[before:])
}

// Real time, because the resends may wait for a mutex that the waiting Send holds.
func TestRouter_keepsReplacedTelegramAfterFailedResend(t *testing.T) {
	tests := []struct {
		name    string
		retain  uint
		failing []int
		newer   []int
		lost    uint16
		want    []int
		further []int
	}{
		{"only one retained", 1, []int{0}, []int{1}, 1, []int{0, 1}, []int{1}},
		{"all fail", 3, []int{0, 1, 2}, []int{3, 4, 5}, 1, []int{0, 1, 2, 5}, []int{5}},
		{"one fails", 3, []int{1}, []int{3, 4, 5}, 2, []int{1, 4, 5}, []int{4, 5}},
		{"more lost than retained", 3, []int{2}, []int{3, 4, 5}, 65535, []int{2, 3, 4, 5}, []int{3, 4, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			router, sock := startRouter(t, RouterConfig{RetainCount: tt.retain})
			sendTelegrams(t, router, int(tt.retain))

			failResendsAfterNewerSends(t, router, sock, tt.newer, tt.failing)

			assertTelegrams(t, "next lost message", resentWithoutPause(t, sock, tt.lost), tt.want...)
			assertTelegrams(t, "further lost message", resentWithoutPause(t, sock, tt.lost), tt.further...)
		})
	}
}

// Real time, because the resends may wait for a mutex that the waiting Send holds.
func TestRouter_limitsReplacedTelegramsAfterFailedResend(t *testing.T) {
	router, sock := startRouter(t, RouterConfig{RetainCount: 2})
	sendTelegrams(t, router, 2)

	failResendsAfterNewerSends(t, router, sock, []int{2, 3}, []int{0, 1})
	failResendsAfterNewerSends(t, router, sock, []int{4, 5}, []int{0, 1, 2, 3})

	assertTelegrams(t, "next lost message", resentWithoutPause(t, sock, 1), 2, 3, 5)
}

// assertGivenUp expects one warning with the limit for each telegram that the router has given up. The
// only other warnings are those about failed resends, which have a reason.
func assertGivenUp(t *testing.T, rec *logRecorder, step string, count int, limit uint) {
	t.Helper()

	warnings := slices.DeleteFunc(aboveDebug(rec.records(t)), func(record logRecord) bool {
		return record["reason"] != nil
	})
	if len(warnings) != count {
		t.Fatalf("%s: expected %d warnings without a reason, got: %v", step, count, warnings)
	}
	for _, warning := range warnings {
		assertLevels(t, []logRecord{warning}, slog.LevelWarn)
		warning.assertField(t, "limit", limit)
	}
	assertNoTelegramContents(t, rec.text())
}

func TestRouter_warnsAboutGivenUpTelegramAfterFailedResend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const retain = 2
		rec := newLogRecorder()
		router, sock := startRouter(t, RouterConfig{RetainCount: retain, Logger: rec.logger()})
		sendTelegrams(t, router, 2)

		sock.refuse(0, 1)
		resentAfterLost(t, sock, 65535)
		sendNow(t, router, 2)
		sendNow(t, router, 3)
		assertGivenUp(t, rec, "0 and 1 are kept", 0, retain)

		sock.refuse(0, 1, 2, 3)
		resentAfterLost(t, sock, 65535)
		sendNow(t, router, 4)
		assertGivenUp(t, rec, "2 replaces 0", 1, retain)
		sendNow(t, router, 5)
		assertGivenUp(t, rec, "3 replaces 1", 2, retain)

		sendNow(t, router, 6)
		assertGivenUp(t, rec, "4 is not due", 2, retain)
		sock.refuse()
		assertTelegrams(t, "next lost message", resentAfterLost(t, sock, 1), 2, 3, 6)
		assertGivenUp(t, rec, "2 and 3 are sent again", 2, retain)
	})
}

// A heldWarning keeps the goroutine that logs a failed resend until the test releases it.
type heldWarning struct {
	slog.Handler
	reached func()
	release <-chan struct{}
}

func (held *heldWarning) Handle(ctx context.Context, record slog.Record) error {
	record.Attrs(func(attr slog.Attr) bool {
		if attr.Key == "reason" {
			held.reached()
			<-held.release
		}
		return true
	})
	return held.Handler.Handle(ctx, record)
}

// The router logs a failed resend without a lock, so that telegrams can be sent while others wait for
// their resend.
func TestRouter_warnsAboutGivenUpTelegramThatWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const retain = 1
		rec := newLogRecorder()
		reached, release := make(chan struct{}), make(chan struct{})
		releaseOnce := sync.OnceFunc(func() { close(release) })
		t.Cleanup(releaseOnce)
		logger := slog.New(&heldWarning{
			Handler: rec.logger().Handler(),
			reached: sync.OnceFunc(func() { close(reached) }),
			release: release,
		})
		router, sock := startRouter(t, RouterConfig{RetainCount: retain, Logger: logger})
		sendTelegrams(t, router, 1)
		sock.refuse(0)
		sock.deliver(t, &knxnet.RoutingLost{Count: 1})
		awaitClosed(t, reached)

		sendNow(t, router, 1)
		resentAfterLost(t, sock, 1)
		assertGivenUp(t, rec, "0 and 1 wait", 0, retain)
		sendNow(t, router, 2)
		assertGivenUp(t, rec, "1 replaces 0", 1, retain)
		// Unlike 0, the next one has never failed.
		resentAfterLost(t, sock, 1)
		sendNow(t, router, 3)
		assertGivenUp(t, rec, "2 replaces 1", 2, retain)
		sendNow(t, router, 4)
		assertGivenUp(t, rec, "3 is not due", 2, retain)

		releaseOnce()
		synctest.Wait()
		assertTelegrams(t, "sends and resend", sentNumbers(sock.sent()), 0, 1, 2, 3, 4, 2)
		assertGivenUp(t, rec, "2 is sent again", 2, retain)
	})
}

// addressForSystemInterface skips the test where the system has no interface for a multicast group,
// for example without a route. The check uses the standard library instead of the code under test,
// so that a defect there fails the test instead of skipping it.
func addressForSystemInterface(t *testing.T) string {
	t.Helper()

	// The system selects a free port, so that no traffic of a real bus arrives.
	group := &net.UDPAddr{IP: net.IPv4(239, 255, 77, 15)}
	conn, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		t.Skipf("the system chooses no interface for a multicast group: %v", err)
	}
	_ = conn.Close()
	return group.String()
}

func TestNewRouter_startsWithDefaultConfig(t *testing.T) {
	router, err := NewRouter(addressForSystemInterface(t), DefaultRouterConfig)
	if err != nil {
		t.Fatalf("expected the system to choose an interface, got: %v", err)
	}
	t.Cleanup(router.Close)

	router.Close()
	awaitClosed(t, router.Inbound())
}
