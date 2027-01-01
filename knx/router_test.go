// Copyright 2027 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package knx

import (
	"container/list"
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

	mu     sync.Mutex
	closed bool
	sends  []sentService
}

type sentService struct {
	service knxnet.ServicePackable
	at      time.Time
}

func (sock *routerSocket) Send(srv knxnet.ServicePackable) error {
	sock.mu.Lock()
	defer sock.mu.Unlock()

	if sock.closed {
		return net.ErrClosed
	}
	sock.sends = append(sock.sends, sentService{srv, time.Now()})
	return nil
}

func (sock *routerSocket) sent() []sentService {
	sock.mu.Lock()
	defer sock.mu.Unlock()

	return slices.Clone(sock.sends)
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

	sock := &routerSocket{inbound: make(chan knxnet.Service)}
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
