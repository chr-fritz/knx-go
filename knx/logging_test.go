// Copyright 2027 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package knx

import (
	"bytes"
	"container/list"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chr-fritz/knx-go/knx/cemi"
	"github.com/chr-fritz/knx-go/knx/knxnet"
	"golang.org/x/net/ipv4"
)

const (
	// logTimeout only bounds a failing test, no test waits for it to pass.
	logTimeout = 5 * time.Second

	firstChannel  = 7
	secondChannel = 9
	wrongChannel  = 99
)

// telegramPayload is printable, so that it is also found when a message contains it as text.
var telegramPayload = []byte("KNXDATA")

// A logRecorder collects the JSON lines of a logger that several workers use concurrently.
type logRecorder struct {
	mu      sync.Mutex
	lines   bytes.Buffer
	changed chan struct{}
}

func newLogRecorder() *logRecorder {
	return &logRecorder{changed: make(chan struct{})}
}

func (rec *logRecorder) Write(line []byte) (int, error) {
	rec.mu.Lock()
	defer rec.mu.Unlock()

	close(rec.changed)
	rec.changed = make(chan struct{})
	return rec.lines.Write(line)
}

// snapshot returns the log and a channel that is closed once the log has changed.
func (rec *logRecorder) snapshot() (string, <-chan struct{}) {
	rec.mu.Lock()
	defer rec.mu.Unlock()

	return rec.lines.String(), rec.changed
}

func (rec *logRecorder) text() string {
	text, _ := rec.snapshot()
	return text
}

func (rec *logRecorder) logger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(rec, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func (rec *logRecorder) records(t *testing.T) []logRecord {
	t.Helper()
	return parseLog(t, rec.text())
}

// await returns the log as soon as it satisfies the condition.
func (rec *logRecorder) await(t *testing.T, condition func([]logRecord) bool) []logRecord {
	t.Helper()

	timeout := time.After(logTimeout)
	for {
		text, changed := rec.snapshot()
		if records := parseLog(t, text); condition(records) {
			return records
		}

		select {
		case <-changed:
		case <-timeout:
			t.Fatalf("expected messages are missing, got:\n%s", text)
		}
	}
}

type logRecord map[string]any

func parseLog(t *testing.T, text string) []logRecord {
	t.Helper()

	var records []logRecord
	for line := range strings.Lines(text) {
		var record logRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

func (record logRecord) hasLevel(level slog.Level) bool {
	return record[slog.LevelKey] == level.String()
}

func (record logRecord) assertField(t *testing.T, key string, want any) {
	t.Helper()

	// JSON numbers arrive as float64.
	if got, ok := record[key]; !ok || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("expected the field %s with %v, got: %v", key, want, record)
	}
}

// assertReason checks that the cause is a field and not a part of the message.
func (record logRecord) assertReason(t *testing.T, want string) {
	t.Helper()

	reason, _ := record["reason"].(string)
	if reason == "" || !strings.Contains(reason, want) {
		t.Errorf("expected a reason with %q, got: %v", want, record)
		return
	}
	if msg, _ := record[slog.MessageKey].(string); strings.Contains(msg, reason) {
		t.Errorf("the message repeats the reason: %v", record)
	}
}

func aboveDebug(records []logRecord) []logRecord {
	return slices.DeleteFunc(slices.Clone(records), func(record logRecord) bool {
		return record.hasLevel(slog.LevelDebug)
	})
}

func assertLevels(t *testing.T, records []logRecord, want ...slog.Level) {
	t.Helper()

	matches := slices.EqualFunc(records, want, logRecord.hasLevel)
	if !matches {
		t.Fatalf("expected the levels %v, got: %v", want, records)
	}
}

func reconnected(records []logRecord) bool {
	return slices.ContainsFunc(records, func(record logRecord) bool {
		return record.hasLevel(slog.LevelInfo) && record["channel"] == float64(secondChannel)
	})
}

func socketClosed(records []logRecord) bool {
	return slices.ContainsFunc(records, func(record logRecord) bool {
		reason, _ := record["reason"].(string)
		return strings.Contains(reason, net.ErrClosed.Error())
	})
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
			t.Errorf("the log contains the telegram contents as %s:\n%s", name, text)
		}
	}
}

// recordDefaultLog replaces slog.Default for the duration of the test.
func recordDefaultLog(t *testing.T) *logRecorder {
	t.Helper()

	// slog.SetDefault also redirects the log package and does not undo that for the initial logger.
	previous, output, flags := slog.Default(), log.Writer(), log.Flags()
	t.Cleanup(func() {
		slog.SetDefault(previous)
		log.SetOutput(output)
		log.SetFlags(flags)
	})

	rec := newLogRecorder()
	slog.SetDefault(rec.logger())
	return rec
}

// udpGatewayConn answers the client that has sent the latest frame.
type udpGatewayConn struct {
	*net.UDPConn
	mu     sync.Mutex
	client net.Addr
}

func (conn *udpGatewayConn) Read(buffer []byte) (int, error) {
	n, client, err := conn.ReadFrom(buffer)
	if err != nil {
		return n, err
	}

	conn.mu.Lock()
	defer conn.mu.Unlock()

	conn.client = client
	return n, nil
}

func (conn *udpGatewayConn) Write(frame []byte) (int, error) {
	conn.mu.Lock()
	defer conn.mu.Unlock()

	return conn.WriteTo(frame, conn.client)
}

// gatewayAnswers holds the status of each answer in turn. Further requests stay unanswered.
type gatewayAnswers struct {
	connections []knxnet.ConnRes
	heartbeats  []knxnet.ErrCode
}

func acceptedConnection(channel uint8) knxnet.ConnRes {
	return knxnet.ConnRes{Channel: channel, Control: knxnet.HostInfo{Protocol: knxnet.UDP4}}
}

func twoConnections() gatewayAnswers {
	return gatewayAnswers{
		connections: []knxnet.ConnRes{acceptedConnection(firstChannel), acceptedConnection(secondChannel)},
	}
}

// A gatewayStub is a KNXnet/IP gateway for one client on the loopback interface.
type gatewayStub struct {
	addr      string
	conn      io.ReadWriteCloser
	answers   gatewayAnswers
	connected chan uint8
}

func startUDPGateway(t *testing.T, answers gatewayAnswers) *gatewayStub {
	t.Helper()

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}

	gw := newGatewayStub(conn.LocalAddr(), answers)
	gw.conn = &udpGatewayConn{UDPConn: conn}

	var worker sync.WaitGroup
	worker.Go(gw.serve)
	t.Cleanup(func() {
		_ = conn.Close()
		worker.Wait()
	})
	return gw
}

func newGatewayStub(addr net.Addr, answers gatewayAnswers) *gatewayStub {
	return &gatewayStub{
		addr:      addr.String(),
		answers:   answers,
		connected: make(chan uint8, len(answers.connections)),
	}
}

func (gw *gatewayStub) serve() {
	buffer := make([]byte, 1024)
	for {
		n, err := gw.conn.Read(buffer)
		if err != nil {
			return
		}

		var request knxnet.Service
		if _, err := knxnet.Unpack(buffer[:n], &request); err == nil {
			gw.answer(request)
		}
	}
}

func (gw *gatewayStub) answer(request knxnet.Service) {
	switch request := request.(type) {
	case *knxnet.ConnReq:
		if len(gw.answers.connections) == 0 {
			return
		}
		res := gw.answers.connections[0]
		gw.answers.connections = gw.answers.connections[1:]
		_, _ = gw.conn.Write(knxnet.AllocAndPack(&res))
		gw.connected <- res.Channel

	case *knxnet.ConnStateReq:
		if len(gw.answers.heartbeats) == 0 {
			return
		}
		res := knxnet.ConnStateRes{Channel: request.Channel, Status: gw.answers.heartbeats[0]}
		gw.answers.heartbeats = gw.answers.heartbeats[1:]
		_, _ = gw.conn.Write(knxnet.AllocAndPack(&res))

	case *knxnet.TunnelReq:
		res := knxnet.TunnelRes{Channel: request.Channel, SeqNumber: request.SeqNumber}
		_, _ = gw.conn.Write(knxnet.AllocAndPack(&res))
	}
}

func (gw *gatewayStub) send(t *testing.T, srv knxnet.ServicePackable) {
	t.Helper()
	gw.sendFrame(t, knxnet.AllocAndPack(srv))
}

func (gw *gatewayStub) sendFrame(t *testing.T, frame []byte) {
	t.Helper()

	if _, err := gw.conn.Write(frame); err != nil {
		t.Fatal(err)
	}
}

func (gw *gatewayStub) awaitConnection(t *testing.T, want uint8) {
	t.Helper()

	if got := receive(t, gw.connected); got != want {
		t.Fatalf("expected a connection with channel %d, got %d", want, got)
	}
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()

	select {
	case value, open := <-ch:
		if !open {
			t.Fatal("the channel is closed")
		}
		return value
	case <-time.After(logTimeout):
		t.Fatal("nothing received")
	}
	panic("unreachable")
}

func awaitClosed[T any](t *testing.T, ch <-chan T) {
	t.Helper()

	select {
	case value, open := <-ch:
		if open {
			t.Fatalf("unexpected value: %v", value)
		}
	case <-time.After(logTimeout):
		t.Fatal("the channel is still open")
	}
}

// quietConfig keeps timers from adding frames to those that a test sends.
func quietConfig(logger *slog.Logger) TunnelConfig {
	return TunnelConfig{
		ResendInterval:    time.Hour,
		HeartbeatInterval: time.Hour,
		ResponseTimeout:   logTimeout,
		Logger:            logger,
	}
}

func openTunnel(t *testing.T, gw *gatewayStub, config TunnelConfig) *Tunnel {
	t.Helper()

	conn, err := NewTunnel(gw.addr, knxnet.TunnelLayerData, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Close)
	return conn
}

func openGroupTunnel(t *testing.T, gw *gatewayStub, config TunnelConfig) GroupTunnel {
	t.Helper()

	conn, err := NewGroupTunnel(gw.addr, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Close)
	return conn
}

func groupTelegram() cemi.LData {
	// The first byte shares its upper bits with the command.
	return buildGroupOutbound(GroupEvent{
		Command:     GroupWrite,
		Source:      cemi.NewIndividualAddr3(1, 1, 1),
		Destination: cemi.NewGroupAddr3(1, 2, 3),
		Data:        append([]byte{0}, telegramPayload...),
	})
}

func tunnelRequest(channel, sequence uint8, payload cemi.Message) *knxnet.TunnelReq {
	return &knxnet.TunnelReq{Channel: channel, SeqNumber: sequence, Payload: payload}
}

func groupIndication(channel, sequence uint8) *knxnet.TunnelReq {
	return tunnelRequest(channel, sequence, &cemi.LDataInd{LData: groupTelegram()})
}

func TestTunnel_logsDisconnectAndReconnect(t *testing.T) {
	rec := newLogRecorder()
	gw := startUDPGateway(t, twoConnections())
	openTunnel(t, gw, quietConfig(rec.logger()))

	gw.send(t, &knxnet.DiscReq{Channel: firstChannel})
	messages := aboveDebug(rec.await(t, reconnected))

	assertLevels(t, messages, slog.LevelWarn, slog.LevelInfo, slog.LevelInfo)
	lost, reconnecting, restored := messages[0], messages[1], messages[2]
	lost.assertReason(t, "")
	lost.assertField(t, "channel", firstChannel)
	reconnecting.assertField(t, "channel", firstChannel)
	restored.assertField(t, "channel", secondChannel)
	for _, message := range messages {
		message.assertField(t, "server", gw.addr)
	}
}

func TestTunnel_logsFailedReconnectAsError(t *testing.T) {
	rejected := knxnet.ErrCode(knxnet.ErrConnectionType)
	rec := newLogRecorder()
	gw := startUDPGateway(t, gatewayAnswers{
		connections: []knxnet.ConnRes{acceptedConnection(firstChannel), {Status: rejected}},
	})
	conn := openTunnel(t, gw, quietConfig(rec.logger()))

	gw.send(t, &knxnet.DiscReq{Channel: firstChannel})
	awaitClosed(t, conn.Inbound())

	messages := aboveDebug(rec.records(t))
	assertLevels(t, messages, slog.LevelWarn, slog.LevelInfo, slog.LevelError)
	failed := messages[2]
	failed.assertReason(t, rejected.Error())
	failed.assertField(t, "server", gw.addr)
	failed.assertField(t, "channel", firstChannel)
}

func TestTunnel_warnsAboutFailedHeartbeat(t *testing.T) {
	badState := knxnet.ErrCode(knxnet.ErrDataConnection)
	tests := []struct {
		name            string
		heartbeats      []knxnet.ErrCode
		interval        time.Duration
		responseTimeout time.Duration
		cause           string
	}{
		{"bad state", []knxnet.ErrCode{badState}, 50 * time.Millisecond, logTimeout, badState.Error()},
		// The timeout ends before the next heartbeat, so that only one of them fails.
		{"no answer", nil, 600 * time.Millisecond, 500 * time.Millisecond, errResponseTimeout.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newLogRecorder()
			answers := twoConnections()
			answers.heartbeats = tt.heartbeats
			gw := startUDPGateway(t, answers)
			config := quietConfig(rec.logger())
			config.HeartbeatInterval = tt.interval
			config.ResponseTimeout = tt.responseTimeout
			openTunnel(t, gw, config)

			messages := aboveDebug(rec.await(t, reconnected))

			assertLevels(t, messages, slog.LevelWarn, slog.LevelWarn, slog.LevelInfo, slog.LevelInfo)
			cause, lost := messages[0], messages[1]
			cause.assertReason(t, tt.cause)
			lost.assertReason(t, "")
			for _, warning := range []logRecord{cause, lost} {
				warning.assertField(t, "server", gw.addr)
				warning.assertField(t, "channel", firstChannel)
			}
		})
	}
}

func TestTunnel_warnsAboutLostTCPConnection(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gw := newGatewayStub(listener.Addr(), twoConnections())
	var worker sync.WaitGroup
	t.Cleanup(func() {
		_ = listener.Close()
		worker.Wait()
	})
	worker.Go(func() {
		client, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = client.Close() }()

		gw.conn = client
		request := make([]byte, 1024)
		if _, err := client.Read(request); err == nil {
			gw.answer(&knxnet.ConnReq{})
		}
	})

	rec := newLogRecorder()
	config := quietConfig(rec.logger())
	config.UseTCP = true
	conn := openTunnel(t, gw, config)
	awaitClosed(t, conn.Inbound())

	messages := aboveDebug(rec.records(t))
	assertLevels(t, messages, slog.LevelWarn, slog.LevelWarn)
	ofSocket, ofTunnel := messages[0], messages[1]
	ofSocket.assertReason(t, io.EOF.Error())
	ofSocket.assertField(t, "server", gw.addr)
	ofTunnel.assertReason(t, "")
	ofTunnel.assertField(t, "server", gw.addr)
	ofTunnel.assertField(t, "channel", firstChannel)
}

func TestTunnel_warnsAboutRejectedMessage(t *testing.T) {
	tests := []struct {
		name     string
		message  knxnet.ServicePackable
		sequence any
	}{
		{"tunnel request with wrong channel", groupIndication(wrongChannel, 42), 42},
		{"tunnel request out of sequence", groupIndication(firstChannel, 42), 42},
		{"acknowledgement", &knxnet.TunnelRes{Channel: wrongChannel}, nil},
		{"disconnect request", &knxnet.DiscReq{Channel: wrongChannel}, nil},
		{"disconnect response", &knxnet.DiscRes{Channel: wrongChannel}, nil},
		{"connection state", &knxnet.ConnStateRes{Channel: wrongChannel}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newLogRecorder()
			gw := startUDPGateway(t, twoConnections())
			conn := openTunnel(t, gw, quietConfig(rec.logger()))

			gw.send(t, tt.message)
			gw.send(t, groupIndication(firstChannel, 0))
			receive(t, conn.Inbound())

			messages := aboveDebug(rec.records(t))
			assertLevels(t, messages, slog.LevelWarn)
			messages[0].assertReason(t, "")
			messages[0].assertField(t, "server", gw.addr)
			messages[0].assertField(t, "channel", firstChannel)
			if tt.sequence != nil {
				messages[0].assertField(t, "sequence", tt.sequence)
			}
			assertNoTelegramContents(t, rec.text())
		})
	}
}

func TestTunnel_socketLogsOnItsLogger(t *testing.T) {
	rec := newLogRecorder()
	gw := startUDPGateway(t, twoConnections())
	conn := openTunnel(t, gw, quietConfig(rec.logger()))

	connResWithoutContent := []byte{6, 16, 2, 6, 0, 6}
	gw.sendFrame(t, connResWithoutContent)
	gw.send(t, groupIndication(firstChannel, 0))
	receive(t, conn.Inbound())

	messages := aboveDebug(rec.records(t))
	assertLevels(t, messages, slog.LevelWarn)
	messages[0].assertReason(t, "")
	messages[0].assertField(t, "server", gw.addr)
}

func TestTunnelClose_logsOnlyDebug(t *testing.T) {
	rec := newLogRecorder()
	gw := startUDPGateway(t, twoConnections())
	conn := openTunnel(t, gw, quietConfig(rec.logger()))

	conn.Close()

	// The worker of the socket ends after Close has returned.
	records := rec.await(t, socketClosed)
	assertLevels(t, aboveDebug(records))
	for _, record := range records {
		record.assertField(t, "server", gw.addr)
	}
}

func TestTunnel_warnsAboutUnrequestedDisconnectResponse(t *testing.T) {
	rec := newLogRecorder()
	gw := startUDPGateway(t, twoConnections())
	conn := openTunnel(t, gw, quietConfig(rec.logger()))

	gw.send(t, &knxnet.DiscRes{Channel: firstChannel})
	awaitClosed(t, conn.Inbound())

	messages := aboveDebug(rec.records(t))
	assertLevels(t, messages, slog.LevelWarn)
	messages[0].assertReason(t, "")
	messages[0].assertField(t, "server", gw.addr)
	messages[0].assertField(t, "channel", firstChannel)
	if connections := len(gw.connected); connections != 1 {
		t.Errorf("expected no reconnect, got %d connections", connections)
	}
}

// reactionTime bounds the wait for a tunnel that may also ignore an event until Close goes on.
const reactionTime = 100 * time.Millisecond

// A closingSocket lets something happen after the disconnect request of Close was sent and before
// Close goes on. Over the network this order is too rare to be tested.
type closingSocket struct {
	duringClose func(sock *closingSocket)
	inbound     chan knxnet.Service
	tunnelEnded <-chan cemi.Message

	heartbeatSent chan struct{}
	failHeartbeat chan struct{}
	connections   atomic.Int32
}

func (sock *closingSocket) Send(request knxnet.ServicePackable) error {
	switch request.(type) {
	case *knxnet.DiscReq:
		sock.duringClose(sock)
		select {
		case <-sock.tunnelEnded:
		case <-time.After(reactionTime):
		}

	case *knxnet.ConnReq:
		sock.connections.Add(1)
		return errors.New("no further connection")

	case *knxnet.ConnStateReq:
		select {
		case sock.heartbeatSent <- struct{}{}:
		default:
		}
		<-sock.failHeartbeat
		return errors.New("heartbeat not sent")
	}
	return nil
}

func (sock *closingSocket) Inbound() <-chan knxnet.Service {
	return sock.inbound
}

func (sock *closingSocket) Close() error {
	return nil
}

func (sock *closingSocket) LocalAddr() net.Addr {
	return &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
}

// serveClosingTunnel starts only the worker of a tunnel, so that every message is its own.
func serveClosingTunnel(config TunnelConfig, duringClose func(*closingSocket)) (*Tunnel, *closingSocket) {
	inbound := make(chan cemi.Message)
	sock := &closingSocket{
		duringClose:   duringClose,
		inbound:       make(chan knxnet.Service),
		tunnelEnded:   inbound,
		heartbeatSent: make(chan struct{}, 1),
		failHeartbeat: make(chan struct{}),
	}
	return serveTunnel(config, sock, inbound), sock
}

func serveTunnel(config TunnelConfig, sock knxnet.Socket, inbound chan cemi.Message) *Tunnel {
	conn := &Tunnel{
		sock:    sock,
		config:  config,
		channel: firstChannel,
		ack:     make(chan *knxnet.TunnelRes),
		inbound: inbound,
		done:    make(chan struct{}),
	}
	conn.wait.Add(1)
	go conn.serve()
	return conn
}

// closeTunnel fails the test when Close does not return.
func closeTunnel(t *testing.T, conn *Tunnel) {
	t.Helper()

	returned := make(chan struct{})
	go func() {
		defer close(returned)
		conn.Close()
	}()
	awaitClosed(t, returned)
}

func TestTunnelClose_logsNoWarningWhileClosing(t *testing.T) {
	tests := []struct {
		name              string
		heartbeatInterval time.Duration
		duringClose       func(sock *closingSocket)
	}{
		{"answer of the gateway", time.Hour, func(sock *closingSocket) {
			sock.inbound <- &knxnet.DiscRes{Channel: firstChannel}
		}},
		{"disconnect request of the gateway", time.Hour, func(sock *closingSocket) {
			sock.inbound <- &knxnet.DiscReq{Channel: firstChannel}
		}},
		{"closed socket", time.Hour, func(sock *closingSocket) {
			close(sock.inbound)
		}},
		{"failed heartbeat", 10 * time.Millisecond, func(sock *closingSocket) {
			<-sock.heartbeatSent
			close(sock.failHeartbeat)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newLogRecorder()
			config := quietConfig(rec.logger())
			config.HeartbeatInterval = tt.heartbeatInterval
			conn, sock := serveClosingTunnel(config, tt.duringClose)

			closeTunnel(t, conn)

			if connections := sock.connections.Load(); connections != 0 {
				t.Errorf("expected no reconnect, got %d connection requests", connections)
			}
			assertLevels(t, aboveDebug(rec.records(t)))
		})
	}
}

// A reconnectingSocket lets a reconnect fail only after Close has sent its disconnect request.
type reconnectingSocket struct {
	closingSocket
	reconnecting chan struct{}
	closing      chan struct{}
}

func (sock *reconnectingSocket) Send(request knxnet.ServicePackable) error {
	switch request.(type) {
	case *knxnet.ConnReq:
		close(sock.reconnecting)
		<-sock.closing
		return errors.New("no further connection")

	case *knxnet.DiscReq:
		close(sock.closing)
	}
	return nil
}

func TestTunnelClose_logsNoErrorAboutReconnect(t *testing.T) {
	rec := newLogRecorder()
	sock := &reconnectingSocket{
		closingSocket: closingSocket{inbound: make(chan knxnet.Service)},
		reconnecting:  make(chan struct{}),
		closing:       make(chan struct{}),
	}
	conn := serveTunnel(quietConfig(rec.logger()), sock, make(chan cemi.Message))
	sock.inbound <- &knxnet.DiscReq{Channel: firstChannel}
	awaitClosed(t, sock.reconnecting)
	before := len(aboveDebug(rec.records(t)))

	closeTunnel(t, conn)

	assertLevels(t, aboveDebug(rec.records(t))[before:])
}

// A slowLog delays each message until the test ends, at most for the reaction time.
type slowLog struct {
	*logRecorder
	testEnded <-chan struct{}
}

func (log *slowLog) Write(line []byte) (int, error) {
	select {
	case <-log.testEnded:
	case <-time.After(reactionTime):
	}
	return log.logRecorder.Write(line)
}

func TestTunnelClose_waitsForLastMessage(t *testing.T) {
	rec := newLogRecorder()
	logger := slog.New(slog.NewJSONHandler(
		&slowLog{rec, t.Context().Done()},
		&slog.HandlerOptions{Level: slog.LevelDebug},
	))
	conn, _ := serveClosingTunnel(quietConfig(logger), func(*closingSocket) {})

	closeTunnel(t, conn)

	exited := slices.ContainsFunc(rec.records(t), func(record logRecord) bool {
		return record[slog.MessageKey] == "tunnel worker exited"
	})
	if !exited {
		t.Errorf("the worker still logs after Close has returned, got until then:\n%s", rec.text())
	}
	select {
	case <-conn.Inbound():
	default:
		t.Error("the inbound channel is still open after Close has returned")
	}
}

func TestTunnel_logsOnItsOwnLogger(t *testing.T) {
	disturbed, quiet := newLogRecorder(), newLogRecorder()
	disturbedGateway := startUDPGateway(t, twoConnections())
	quietGateway := startUDPGateway(t, twoConnections())
	openTunnel(t, disturbedGateway, quietConfig(disturbed.logger()))
	quietConn := openTunnel(t, quietGateway, quietConfig(quiet.logger()))

	disturbedGateway.send(t, &knxnet.DiscReq{Channel: firstChannel})
	disturbedRecords := disturbed.await(t, reconnected)
	quietGateway.send(t, groupIndication(firstChannel, 0))
	receive(t, quietConn.Inbound())
	quietRecords := quiet.records(t)

	assertLevels(t, aboveDebug(quietRecords))
	for _, record := range disturbedRecords {
		record.assertField(t, "server", disturbedGateway.addr)
	}
	for _, record := range quietRecords {
		record.assertField(t, "server", quietGateway.addr)
	}
}

func TestGroupTunnel_silentWithoutLogger(t *testing.T) {
	rec := recordDefaultLog(t)
	gw := startUDPGateway(t, twoConnections())
	conn := openGroupTunnel(t, gw, quietConfig(nil))
	gw.awaitConnection(t, firstChannel)

	gw.send(t, groupIndication(wrongChannel, 0))
	gw.send(t, tunnelRequest(firstChannel, 0, &cemi.LDataCon{LData: groupTelegram()}))
	gw.send(t, &knxnet.DiscReq{Channel: firstChannel})
	gw.awaitConnection(t, secondChannel)
	gw.send(t, groupIndication(secondChannel, 0))
	receive(t, conn.Inbound())
	conn.Close()
	awaitClosed(t, conn.Inbound())

	if text := rec.text(); text != "" {
		t.Errorf("unexpected output on the default logger:\n%s", text)
	}
}

func TestGroupTunnel_logsOtherMessagesAsDebug(t *testing.T) {
	toDevice := groupTelegram()
	toDevice.Control2 &^= cemi.Control2GroupAddr
	withoutData := groupTelegram()
	withoutData.Data = &cemi.ControlData{}

	tests := []struct {
		name    string
		message cemi.Message
	}{
		{"confirmation", &cemi.LDataCon{LData: groupTelegram()}},
		{"indication to a device", &cemi.LDataInd{LData: toDevice}},
		{"indication without application data", &cemi.LDataInd{LData: withoutData}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newLogRecorder()
			gw := startUDPGateway(t, twoConnections())
			conn := openGroupTunnel(t, gw, quietConfig(rec.logger()))

			// After the first event every worker has logged its start.
			gw.send(t, groupIndication(firstChannel, 0))
			receive(t, conn.Inbound())
			before := len(rec.records(t))

			gw.send(t, tunnelRequest(firstChannel, 1, tt.message))
			records := rec.await(t, func(records []logRecord) bool { return len(records) > before })

			assertLevels(t, records[before:], slog.LevelDebug)
			records[before].assertField(t, "server", gw.addr)
			assertNoTelegramContents(t, rec.text())
		})
	}
}

func TestGroupTunnel_logsNoTransmittedTelegram(t *testing.T) {
	rec := newLogRecorder()
	gw := startUDPGateway(t, twoConnections())
	conn := openGroupTunnel(t, gw, quietConfig(rec.logger()))

	gw.send(t, groupIndication(firstChannel, 0))
	event := receive(t, conn.Inbound())
	if err := conn.Send(event); err != nil {
		t.Fatal(err)
	}

	assertLevels(t, aboveDebug(rec.records(t)))
	assertNoTelegramContents(t, rec.text())
}

// The dummy socket replaces the multicast socket, which not every CI runner can open.
func TestRouter_logsOnLoggerOfConfig(t *testing.T) {
	rec := newLogRecorder()
	client, gateway := newDummySockets()
	router := &Router{
		sock:     client,
		config:   RouterConfig{RetainCount: 1, Logger: rec.logger()},
		inbound:  make(chan cemi.Message),
		retainer: list.New(),
	}
	go router.serve()

	if err := gateway.sendAny(&knxnet.RoutingInd{Payload: &cemi.LDataInd{LData: groupTelegram()}}); err != nil {
		t.Fatal(err)
	}
	receive(t, router.Inbound())
	router.Close()
	awaitClosed(t, router.Inbound())

	records := rec.records(t)
	if len(records) == 0 {
		t.Error("expected messages of the router")
	}
	assertLevels(t, aboveDebug(records))
	assertNoTelegramContents(t, rec.text())
}

// loopbackInterface keeps the multicast group of a test on this computer.
func loopbackInterface(t *testing.T) *net.Interface {
	t.Helper()

	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(interfaces, func(ifi net.Interface) bool {
		return ifi.Flags&net.FlagLoopback != 0 && ifi.Flags&net.FlagUp != 0
	})
	if i < 0 {
		t.Skip("no loopback interface")
	}
	return &interfaces[i]
}

// joinableAddress skips the test where the system cannot join a multicast group. The check does not
// use the code under test, so that a defect there fails the test instead of skipping it.
func joinableAddress(t *testing.T, ifi *net.Interface) string {
	t.Helper()

	// The system selects a free port, so that no traffic of a real bus arrives.
	group := &net.UDPAddr{IP: net.IPv4(239, 255, 77, 12)}
	conn, err := net.ListenUDP("udp4", group)
	if err != nil {
		t.Skipf("cannot listen on a multicast address: %v", err)
	}
	defer func() { _ = conn.Close() }()
	if err := ipv4.NewPacketConn(conn).JoinGroup(ifi, group); err != nil {
		t.Skipf("cannot join a multicast group: %v", err)
	}
	return group.String()
}

func assertRouterLog(t *testing.T, records []logRecord, address string) {
	t.Helper()

	assertLevels(t, aboveDebug(records))
	for _, record := range records {
		record.assertField(t, "multicastAddress", address)
	}
}

func TestNewRouter_addsMulticastAddress(t *testing.T) {
	ifi := loopbackInterface(t)
	address := joinableAddress(t, ifi)
	rec := newLogRecorder()
	router, err := NewRouter(address, RouterConfig{Interface: ifi, Logger: rec.logger()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(router.Close)

	router.Close()
	awaitClosed(t, router.Inbound())

	assertRouterLog(t, rec.await(t, socketClosed), address)
}

func TestNewGroupRouter_addsMulticastAddress(t *testing.T) {
	ifi := loopbackInterface(t)
	address := joinableAddress(t, ifi)
	rec := newLogRecorder()
	router, err := NewGroupRouter(address, RouterConfig{Interface: ifi, Logger: rec.logger()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(router.Close)

	// The socket also receives datagrams to its port on the loopback interface.
	port := router.sock.LocalAddr().(*net.UDPAddr).Port
	sender, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sender.Close() })
	send := func(message cemi.Message) {
		if _, err := sender.Write(knxnet.AllocAndPack(&knxnet.RoutingInd{Payload: message})); err != nil {
			t.Fatal(err)
		}
	}

	// After the first event every worker has logged its start.
	send(&cemi.LDataInd{LData: groupTelegram()})
	receive(t, router.Inbound())
	before := len(rec.records(t))
	send(&cemi.LDataCon{LData: groupTelegram()})
	rec.await(t, func(records []logRecord) bool { return len(records) > before })

	router.Close()
	awaitClosed(t, router.Inbound())

	assertRouterLog(t, rec.await(t, socketClosed), address)
	assertNoTelegramContents(t, rec.text())
}

func TestNewGroupRouter_silentWithoutLogger(t *testing.T) {
	ifi := loopbackInterface(t)
	address := joinableAddress(t, ifi)
	rec := recordDefaultLog(t)
	router, err := NewGroupRouter(address, RouterConfig{Interface: ifi})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(router.Close)

	router.Close()
	awaitClosed(t, router.Inbound())

	if text := rec.text(); text != "" {
		t.Errorf("unexpected output on the default logger:\n%s", text)
	}
}
