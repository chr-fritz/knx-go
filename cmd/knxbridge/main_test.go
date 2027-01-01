// Copyright 2027 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chr-fritz/knx-go/knx/cemi"
	"github.com/chr-fritz/knx-go/knx/knxnet"
	"golang.org/x/net/ipv4"
)

const (
	// bridgeTimeout only bounds a failing test, no test waits for it to pass.
	bridgeTimeout = 5 * time.Second

	runBridgeEnv  = "KNXBRIDGE_TEST_RUN_MAIN"
	tunnelChannel = 7
)

// telegramPayload is printable, so that it is also found when a message contains it as text.
var telegramPayload = []byte("KNXDATA")

// TestMain turns the test binary into the bridge when startBridge starts it.
func TestMain(m *testing.M) {
	if os.Getenv(runBridgeEnv) == "" {
		os.Exit(m.Run())
	}

	// The bridge never ends on its own. Its input closes with the test process, even after a crash.
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}()
	main()
}

// A bridgeOutput collects what the bridge writes to its standard output.
type bridgeOutput struct {
	mu      sync.Mutex
	text    bytes.Buffer
	changed chan struct{}
}

func (out *bridgeOutput) Write(data []byte) (int, error) {
	out.mu.Lock()
	defer out.mu.Unlock()

	close(out.changed)
	out.changed = make(chan struct{})
	return out.text.Write(data)
}

// snapshot returns the output and a channel that is closed once there is more.
func (out *bridgeOutput) snapshot() (string, <-chan struct{}) {
	out.mu.Lock()
	defer out.mu.Unlock()

	return out.text.String(), out.changed
}

// await returns the first message that satisfies the condition.
func (out *bridgeOutput) await(t *testing.T, what string, condition func(logRecord) bool) logRecord {
	t.Helper()

	return out.awaitIndex(t, what, func(records []logRecord) int {
		return slices.IndexFunc(records, condition)
	})
}

// awaitIndex returns the message that find selects, a negative index waits for more output.
func (out *bridgeOutput) awaitIndex(t *testing.T, what string, find func([]logRecord) int) logRecord {
	t.Helper()

	timeout := time.After(bridgeTimeout)
	for {
		text, changed := out.snapshot()
		records := parseOutput(t, text)
		if i := find(records); i >= 0 {
			return records[i]
		}

		select {
		case <-changed:
		case <-timeout:
			t.Fatalf("no message about %s, got:\n%s", what, text)
		}
	}
}

type logRecord map[string]string

func (record logRecord) hasLevel(level slog.Level) bool {
	return record[slog.LevelKey] == level.String()
}

func parseOutput(t *testing.T, text string) []logRecord {
	t.Helper()

	var records []logRecord
	for line := range strings.Lines(text) {
		// The rest of an incomplete last line is still to come.
		line, complete := strings.CutSuffix(line, "\n")
		if !complete {
			break
		}
		record, err := parseSlogText(line)
		if err != nil {
			t.Fatalf("the output is no slog text: %v\n%s", err, line)
		}
		records = append(records, record)
	}
	return records
}

func parseSlogText(line string) (logRecord, error) {
	record := logRecord{}
	for rest := line; rest != ""; rest = strings.TrimPrefix(rest, " ") {
		key, value, found := strings.Cut(rest, "=")
		if !found || key == "" || strings.ContainsAny(key, " \"") {
			return nil, fmt.Errorf("no key=value at %q", rest)
		}

		quoted, err := strconv.QuotedPrefix(value)
		if err != nil {
			record[key], _, _ = strings.Cut(value, " ")
			rest = value[len(record[key]):]
			continue
		}
		if record[key], err = strconv.Unquote(quoted); err != nil {
			return nil, err
		}
		rest = value[len(quoted):]
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(record[slog.LevelKey])); err != nil {
		return nil, err
	}
	return record, nil
}

func startBridge(t *testing.T, gatewayAddr, otherAddr string) *bridgeOutput {
	t.Helper()

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	output := &bridgeOutput{changed: make(chan struct{})}
	// The context ends before the cleanup runs and kills the bridge.
	cmd := exec.CommandContext(t.Context(), executable, gatewayAddr, otherAddr)
	cmd.Env = append(os.Environ(), runBridgeEnv+"=1")
	cmd.Stdout = output
	cmd.Stderr = t.Output()
	if _, err := cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Wait() })
	return output
}

// A gatewayStub acknowledges every telegram.
type gatewayStub struct {
	conn *net.UDPConn
	// connections holds the status of each connection in turn. Further ones are accepted.
	connections []knxnet.ErrCode
	clients     chan net.Addr
	telegrams   chan *knxnet.TunnelReq
}

func startGateway(t *testing.T, connections ...knxnet.ErrCode) *gatewayStub {
	t.Helper()

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}

	gw := &gatewayStub{conn, connections, make(chan net.Addr, 1), make(chan *knxnet.TunnelReq, 1)}
	var worker sync.WaitGroup
	worker.Go(gw.serve)
	t.Cleanup(func() {
		_ = conn.Close()
		worker.Wait()
	})
	return gw
}

func (gw *gatewayStub) addr() string {
	return gw.conn.LocalAddr().String()
}

func (gw *gatewayStub) serve() {
	buffer := make([]byte, 1024)
	for {
		n, client, err := gw.conn.ReadFrom(buffer)
		if err != nil {
			return
		}

		var request knxnet.Service
		if _, err := knxnet.Unpack(buffer[:n], &request); err == nil {
			gw.answer(client, request)
		}
	}
}

func (gw *gatewayStub) answer(client net.Addr, request knxnet.Service) {
	switch request := request.(type) {
	case *knxnet.ConnReq:
		res := knxnet.ConnRes{Channel: tunnelChannel, Control: knxnet.HostInfo{Protocol: knxnet.UDP4}}
		if len(gw.connections) > 0 {
			res.Status = gw.connections[0]
			gw.connections = gw.connections[1:]
		}
		_ = gw.send(client, &res)
		offer(gw.clients, client)

	case *knxnet.TunnelReq:
		_ = gw.send(client, &knxnet.TunnelRes{Channel: request.Channel, SeqNumber: request.SeqNumber})
		offer(gw.telegrams, request)
	}
}

func (gw *gatewayStub) send(client net.Addr, srv knxnet.ServicePackable) error {
	_, err := gw.conn.WriteTo(knxnet.AllocAndPack(srv), client)
	return err
}

// offer drops repeated requests that no test waits for.
func offer[T any](ch chan<- T, value T) {
	select {
	case ch <- value:
	default:
	}
}

func receive[T any](t *testing.T, what string, ch <-chan T, output *bridgeOutput) T {
	t.Helper()

	select {
	case value := <-ch:
		return value
	case <-time.After(bridgeTimeout):
		text, _ := output.snapshot()
		t.Fatalf("no %s received, output of the bridge:\n%s", what, text)
	}
	panic("unreachable")
}

func telegram(source cemi.IndividualAddr, destination cemi.GroupAddr) *knxnet.TunnelReq {
	return &knxnet.TunnelReq{
		Channel: tunnelChannel,
		Payload: &cemi.LDataInd{LData: cemi.LData{
			Control1:    cemi.Control1StdFrame,
			Control2:    cemi.Control2GroupAddr | cemi.Control2Hops(6),
			Source:      source,
			Destination: uint16(destination),
			Data: &cemi.AppData{
				Command: cemi.GroupValueWrite,
				// The first byte shares its upper bits with the command.
				Data: append([]byte{0}, telegramPayload...),
			},
		}},
	}
}

// base64Within returns the characters that data yields after offset other bytes, without the
// characters at both ends that depend on its neighbours.
func base64Within(data []byte, offset int) string {
	padded := append(make([]byte, offset), data...)
	encoded := base64.RawStdEncoding.EncodeToString(padded)
	return encoded[(offset*8+5)/6 : len(padded)*8/6]
}

func assertNoTelegramContents(t *testing.T, text string) {
	t.Helper()

	goSyntax := fmt.Sprintf("%#v", telegramPayload)
	_, goSyntax, _ = strings.Cut(strings.TrimSuffix(goSyntax, "}"), "{")
	forms := map[string]string{
		"text":            string(telegramPayload),
		"hex":             hex.EncodeToString(telegramPayload),
		"hex with spaces": fmt.Sprintf("% x", telegramPayload),
		"decimal":         strings.Trim(fmt.Sprintf("%d", telegramPayload), "[]"),
		"Go syntax":       goSyntax,
		"base64":          base64Within(telegramPayload, 0),
		"base64 after 1":  base64Within(telegramPayload, 1),
		"base64 after 2":  base64Within(telegramPayload, 2),
	}
	for name, form := range forms {
		if strings.Contains(strings.ToLower(text), strings.ToLower(form)) {
			t.Errorf("the output contains the telegram contents as %s:\n%s", name, text)
		}
	}
}

// assertRelayed checks that the bridge forwards the contents of an indication as a request.
func assertRelayed(t *testing.T, sent, relayed *knxnet.TunnelReq) {
	t.Helper()

	want := sent.Payload.(*cemi.LDataInd)
	got, ok := relayed.Payload.(*cemi.LDataReq)
	if !ok {
		t.Fatalf("expected a data request, got %T", relayed.Payload)
	}
	if got.Source != want.Source || got.Destination != want.Destination {
		t.Errorf("expected a telegram from %v to %#x, got one from %v to %#x",
			want.Source, want.Destination, got.Source, got.Destination)
	}
	if !reflect.DeepEqual(got.Data, want.Data) {
		t.Errorf("expected the application data %+v, got %+v", want.Data, got.Data)
	}
}

func TestBridge_logsRelayedTelegramsAndLostConnection(t *testing.T) {
	gateway, other := startGateway(t), startGateway(t)
	output := startBridge(t, gateway.addr(), other.addr())
	gatewayClient := receive(t, "connection", gateway.clients, output)
	otherClient := receive(t, "connection", other.clients, output)

	directions := []struct {
		from, to    *gatewayStub
		client      net.Addr
		source      cemi.IndividualAddr
		destination cemi.GroupAddr
	}{
		{gateway, other, gatewayClient, cemi.NewIndividualAddr3(1, 1, 10), cemi.NewGroupAddr3(1, 2, 3)},
		{other, gateway, otherClient, cemi.NewIndividualAddr3(2, 2, 20), cemi.NewGroupAddr3(4, 5, 6)},
	}
	for _, direction := range directions {
		sent := telegram(direction.source, direction.destination)
		if err := direction.from.send(direction.client, sent); err != nil {
			t.Fatal(err)
		}
		assertRelayed(t, sent, receive(t, "telegram", direction.to.telegrams, output))

		relayed := output.await(t, "the relayed telegram", func(record logRecord) bool {
			return record["source"] == direction.source.String()
		})
		if relayed["destination"] != direction.destination.String() ||
			!relayed.hasLevel(slog.LevelDebug) {
			t.Errorf("expected a debug message with destination %v, got: %v", direction.destination, relayed)
		}
	}

	if err := gateway.send(gatewayClient, &knxnet.DiscReq{Channel: tunnelChannel}); err != nil {
		t.Fatal(err)
	}
	lost := output.await(t, "the lost connection", func(record logRecord) bool {
		return record.hasLevel(slog.LevelWarn) && record["server"] == gateway.addr()
	})
	if lost["reason"] == "" {
		t.Errorf("expected a reason, got: %v", lost)
	}

	text, _ := output.snapshot()
	assertNoTelegramContents(t, text)
}

// assertNamesSide checks that the address is the only one in a field and no part of the reason.
func assertNamesSide(t *testing.T, warning logRecord, field, addr string) {
	t.Helper()

	for _, key := range []string{"server", "multicastAddress"} {
		want := ""
		if key == field {
			want = addr
		}
		if warning[key] != want {
			t.Errorf("expected the field %s with %q, got: %v", key, want, warning)
		}
	}
	// An error of the system may name the address too, but not at its start.
	if reason := warning["reason"]; reason == "" || strings.HasPrefix(reason, addr) {
		t.Errorf("expected a reason with only the cause, got: %v", warning)
	}
}

func TestBridge_namesSideThatRejectsConnection(t *testing.T) {
	t.Run("gateway", func(t *testing.T) {
		gateway, other := startGateway(t, knxnet.ErrConnectionType), startGateway(t)
		assertNamesSide(t, awaitFailedCreation(t, gateway.addr(), other.addr()), "server", gateway.addr())
	})
	t.Run("other", func(t *testing.T) {
		gateway, other := startGateway(t), startGateway(t, knxnet.ErrConnectionType)
		assertNamesSide(t, awaitFailedCreation(t, gateway.addr(), other.addr()), "server", other.addr())
	})
}

// awaitFailedCreation relies on the library, which reports a rejected first connection only as an
// error to its caller.
func awaitFailedCreation(t *testing.T, gatewayAddr, otherAddr string) logRecord {
	t.Helper()

	output := startBridge(t, gatewayAddr, otherAddr)
	return output.await(t, "the failed creation", func(record logRecord) bool {
		return record.hasLevel(slog.LevelWarn)
	})
}

func TestBridge_namesRouterThatFailsToStart(t *testing.T) {
	multicastAddr := unusableMulticastAddress(t)
	gateway := startGateway(t)

	warning := awaitFailedCreation(t, gateway.addr(), multicastAddr)

	assertNamesSide(t, warning, "multicastAddress", multicastAddr)
}

// unusableMulticastAddress skips the test where the system opens the address. Linux refuses the
// port to an ordinary user, macOS refuses to join without an interface.
func unusableMulticastAddress(t *testing.T) string {
	t.Helper()

	group := &net.UDPAddr{IP: net.IPv4(239, 255, 77, 13), Port: 1}
	conn, err := net.ListenUDP("udp4", group)
	if err != nil {
		return group.String()
	}
	defer func() { _ = conn.Close() }()
	if err := ipv4.NewPacketConn(conn).JoinGroup(nil, group); err == nil {
		t.Skip("a router starts on every multicast address")
	}
	return group.String()
}

func TestBridge_namesSideThatIsLostForGood(t *testing.T) {
	// The bridge connects again after it has ended. Only the reconnect of the tunnel is rejected, so
	// that no failed creation follows.
	rejectReconnect := []knxnet.ErrCode{knxnet.NoError, knxnet.ErrConnectionType}
	t.Run("gateway", func(t *testing.T) {
		gateway, other := startGateway(t, rejectReconnect...), startGateway(t)
		assertNamesSide(t, awaitTermination(t, gateway, other, gateway), "server", gateway.addr())
	})
	t.Run("other", func(t *testing.T) {
		gateway, other := startGateway(t), startGateway(t, rejectReconnect...)
		assertNamesSide(t, awaitTermination(t, gateway, other, other), "server", other.addr())
	})
}

// awaitTermination disconnects the lost side and returns the warning that follows the error of its
// tunnel.
func awaitTermination(t *testing.T, gateway, other, lost *gatewayStub) logRecord {
	t.Helper()

	output := startBridge(t, gateway.addr(), other.addr())
	clients := map[*gatewayStub]net.Addr{
		gateway: receive(t, "connection", gateway.clients, output),
		other:   receive(t, "connection", other.clients, output),
	}
	if err := lost.send(clients[lost], &knxnet.DiscReq{Channel: tunnelChannel}); err != nil {
		t.Fatal(err)
	}

	return output.awaitIndex(t, "the terminated bridge", func(records []logRecord) int {
		failed := slices.IndexFunc(records, func(record logRecord) bool {
			return record.hasLevel(slog.LevelError)
		})
		if failed < 0 {
			return -1
		}
		next := slices.IndexFunc(records[failed:], func(record logRecord) bool {
			return record.hasLevel(slog.LevelWarn)
		})
		if next < 0 {
			return -1
		}
		return failed + next
	})
}
