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
)

// A routerSocket has no buffer, so that a delivered service has reached the router.
type routerSocket struct {
	inbound   chan knxnet.Service
	closeOnce sync.Once
}

func (sock *routerSocket) Send(knxnet.ServicePackable) error {
	return nil
}

func (sock *routerSocket) Inbound() <-chan knxnet.Service {
	return sock.inbound
}

func (sock *routerSocket) Close() error {
	sock.closeOnce.Do(func() { close(sock.inbound) })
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

// startRouter must run in a synctest bubble, which also fails the test if a worker never ends.
func startRouter(t *testing.T, config RouterConfig) (*Router, *routerSocket) {
	t.Helper()

	sock := &routerSocket{inbound: make(chan knxnet.Service)}
	router := &Router{
		sock:     sock,
		config:   checkRouterConfig(config),
		inbound:  make(chan cemi.Message),
		retainer: list.New(),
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
