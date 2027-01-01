// Copyright 2027 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package knxnet

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/ipv4"
)

// socketTimeout only bounds a failing test, no test waits for it to pass.
const socketTimeout = 5 * time.Second

var tunnelNetworks = []string{"udp", "tcp"}

// telegramPayload is printable, so that it is also found when a message contains it as text.
var telegramPayload = []byte("KNXDATA")

// A logRecorder collects the JSON lines of a logger that the socket worker uses concurrently.
type logRecorder struct {
	mu    sync.Mutex
	lines bytes.Buffer
}

func (rec *logRecorder) Write(line []byte) (int, error) {
	rec.mu.Lock()
	defer rec.mu.Unlock()

	return rec.lines.Write(line)
}

func (rec *logRecorder) text() string {
	rec.mu.Lock()
	defer rec.mu.Unlock()

	return rec.lines.String()
}

func (rec *logRecorder) logger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(rec, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

type logRecord map[string]any

func (rec *logRecorder) records(t *testing.T) []logRecord {
	t.Helper()

	var records []logRecord
	for line := range strings.Lines(rec.text()) {
		var record logRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		records = append(records, record)
	}
	return records
}

func (rec *logRecorder) withLevel(t *testing.T, level slog.Level) []logRecord {
	t.Helper()

	return slices.DeleteFunc(rec.records(t), func(record logRecord) bool {
		return record[slog.LevelKey] != level.String()
	})
}

// singleWarning fails the test unless exactly one warning and nothing above it was logged.
func (rec *logRecorder) singleWarning(t *testing.T) logRecord {
	t.Helper()

	warnings := rec.withLevel(t, slog.LevelWarn)
	if len(warnings) != 1 || len(rec.withLevel(t, slog.LevelError)) != 0 {
		t.Fatalf("expected exactly one warning and no error, got:\n%s", rec.text())
	}
	return warnings[0]
}

func (rec *logRecorder) assertOnlyDebug(t *testing.T) {
	t.Helper()

	for _, record := range rec.records(t) {
		if record[slog.LevelKey] != slog.LevelDebug.String() {
			t.Errorf("expected only debug messages, got: %v", record)
		}
	}
}

// assertReason checks that the cause is a field and not a part of the message.
func assertReason(t *testing.T, record logRecord, want string) {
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

	rec := &logRecorder{}
	slog.SetDefault(rec.logger())
	return rec
}

// udpGateway sends to one client, as a connected socket would.
type udpGateway struct {
	*net.UDPConn
	client net.Addr
}

func (gw *udpGateway) Write(frame []byte) (int, error) {
	return gw.WriteTo(frame, gw.client)
}

// dialGateway connects a socket to a gateway on the loopback interface and returns both ends.
func dialGateway(t *testing.T, network string, opts ...SocketOption) (*TunnelSocket, io.WriteCloser) {
	t.Helper()

	if network == "tcp" {
		return dialTCPGateway(t, opts...)
	}
	return dialUDPGateway(t, opts...)
}

func dialUDPGateway(t *testing.T, opts ...SocketOption) (*TunnelSocket, io.WriteCloser) {
	t.Helper()

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	sock, err := DialTunnelUDP(conn.LocalAddr().String(), opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sock.Close() })

	return sock, &udpGateway{conn, sock.LocalAddr()}
}

func dialTCPGateway(t *testing.T, opts ...SocketOption) (*TunnelSocket, io.WriteCloser) {
	t.Helper()

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()

	sock, err := DialTunnelTCP(listener.Addr().String(), opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sock.Close() })

	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return sock, conn
}

func sendFrame(t *testing.T, gateway io.Writer, frame []byte) {
	t.Helper()

	if _, err := gateway.Write(frame); err != nil {
		t.Fatal(err)
	}
}

// awaitService returns after the worker has logged everything about the frames before this one.
func awaitService(t *testing.T, sock *TunnelSocket, want ServiceID) {
	t.Helper()

	select {
	case srv, open := <-sock.Inbound():
		if !open {
			t.Fatal("the socket stopped receiving")
		}
		if srv.Service() != want {
			t.Fatalf("expected service %v, got %v", want, srv.Service())
		}
	case <-time.After(socketTimeout):
		t.Fatal("no service received")
	}
}

// awaitClosed returns after the worker has logged why it stopped.
func awaitClosed(t *testing.T, sock Socket) {
	t.Helper()

	select {
	case srv, open := <-sock.Inbound():
		if open {
			t.Fatalf("unexpected service %v", srv.Service())
		}
	case <-time.After(socketTimeout):
		t.Fatal("the inbound channel is still open")
	}
}

func connStateResFrame() []byte {
	return AllocAndPack(&ConnStateRes{Channel: 1})
}

// undecodableFrame has a valid header, so that a stream continues with the next frame.
func undecodableFrame() []byte {
	return []byte{6, 16, 2, 6, 0, 6}
}

// tunnelReqFrame contains telegramPayload and claims dataLength bytes of application data.
func tunnelReqFrame(dataLength byte) []byte {
	frame := []byte{6, 16, 4, 0x20, 0, 0, 4, 1, 0, 0, 0x29, 0, 0xbc, 0xe0, 0x10, 1, 0, 1, dataLength, 0, 0x80}
	frame = append(frame, telegramPayload...)
	frame[5] = byte(len(frame))
	return frame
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

func TestDialTunnel_warnsAboutInvalidFrame(t *testing.T) {
	for _, network := range tunnelNetworks {
		t.Run(network, func(t *testing.T) {
			rec := &logRecorder{}
			sock, gateway := dialGateway(t, network, WithLogger(rec.logger()))

			sendFrame(t, gateway, undecodableFrame())
			sendFrame(t, gateway, connStateResFrame())
			awaitService(t, sock, ConnStateResService)

			assertReason(t, rec.singleWarning(t), "")
		})
	}
}

func TestDialTunnelTCP_warnsAboutInvalidHeader(t *testing.T) {
	rec := &logRecorder{}
	sock, gateway := dialTCPGateway(t, WithLogger(rec.logger()))

	sendFrame(t, gateway, []byte{6, 17, 2, 8, 0, 8, 1, 0})
	awaitClosed(t, sock)

	assertReason(t, rec.singleWarning(t), ErrHeaderVersion.Error())
}

func TestDialTunnelTCP_warnsAboutInvalidFrameLength(t *testing.T) {
	rec := &logRecorder{}
	sock, gateway := dialTCPGateway(t, WithLogger(rec.logger()))

	sendFrame(t, gateway, []byte{6, 16, 2, 8, 0, 5})
	awaitClosed(t, sock)

	warning := rec.singleWarning(t)
	assertReason(t, warning, "")
	if warning["length"] != 5.0 {
		t.Errorf("expected the field length with 5, got: %v", warning)
	}
}

func TestDialTunnelUDP_warnsAboutUnreachableGateway(t *testing.T) {
	rec := &logRecorder{}
	sock, gateway := dialUDPGateway(t, WithLogger(rec.logger()))

	if err := gateway.Close(); err != nil {
		t.Fatal(err)
	}
	// The closed port refuses the datagram, which the pending read of the socket reports.
	if err := sock.Send(&ConnStateReq{Channel: 1}); err != nil {
		t.Fatal(err)
	}
	awaitClosed(t, sock)

	assertReason(t, rec.singleWarning(t), "refused")
}

func TestDialTunnelTCP_warnsAboutLostConnection(t *testing.T) {
	tests := []struct {
		name     string
		received []byte
		reason   error
	}{
		{"between two frames", nil, io.EOF},
		{"within a frame", connStateResFrame()[:7], io.ErrUnexpectedEOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &logRecorder{}
			sock, gateway := dialTCPGateway(t, WithLogger(rec.logger()))

			sendFrame(t, gateway, tt.received)
			if err := gateway.Close(); err != nil {
				t.Fatal(err)
			}
			awaitClosed(t, sock)

			assertReason(t, rec.singleWarning(t), tt.reason.Error())
		})
	}
}

func TestDialTunnelTCP_logsEndAfterRequest(t *testing.T) {
	tests := []struct {
		name    string
		request ServicePackable
		level   slog.Level
	}{
		{"disconnect request", &DiscReq{Channel: 1}, slog.LevelDebug},
		{"other request", &ConnStateReq{Channel: 1}, slog.LevelWarn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &logRecorder{}
			sock, gateway := dialTCPGateway(t, WithLogger(rec.logger()))

			if err := sock.Send(tt.request); err != nil {
				t.Fatal(err)
			}
			if _, err := io.ReadFull(gateway.(io.Reader), make([]byte, Size(tt.request))); err != nil {
				t.Fatal(err)
			}
			if err := gateway.Close(); err != nil {
				t.Fatal(err)
			}
			awaitClosed(t, sock)

			if tt.level == slog.LevelDebug {
				rec.assertOnlyDebug(t)
				return
			}
			assertReason(t, rec.singleWarning(t), io.EOF.Error())
		})
	}
}

func TestTunnelSocketClose_logsOnlyDebug(t *testing.T) {
	for _, network := range tunnelNetworks {
		t.Run(network, func(t *testing.T) {
			rec := &logRecorder{}
			sock, _ := dialGateway(t, network, WithLogger(rec.logger()))

			if err := sock.Close(); err != nil {
				t.Fatal(err)
			}
			awaitClosed(t, sock)

			rec.assertOnlyDebug(t)
			closed := slices.DeleteFunc(rec.records(t), func(record logRecord) bool {
				return record["reason"] == nil
			})
			if len(closed) != 1 {
				t.Fatalf("expected one message with a reason, got:\n%s", rec.text())
			}
			assertReason(t, closed[0], net.ErrClosed.Error())
		})
	}
}

// A slowLog makes a message visible that is logged only after its reader went on.
type slowLog struct {
	*logRecorder
}

func (log slowLog) Write(line []byte) (int, error) {
	time.Sleep(20 * time.Millisecond)
	return log.logRecorder.Write(line)
}

func TestTunnelSocketClose_endsWithLastMessage(t *testing.T) {
	for _, network := range tunnelNetworks {
		t.Run(network, func(t *testing.T) {
			rec := &logRecorder{}
			logger := slog.New(slog.NewJSONHandler(slowLog{rec}, &slog.HandlerOptions{Level: slog.LevelDebug}))
			sock, _ := dialGateway(t, network, WithLogger(logger))

			if err := sock.Close(); err != nil {
				t.Fatal(err)
			}
			awaitClosed(t, sock)

			if text := rec.text(); !strings.Contains(text, "socket worker exited") {
				t.Errorf("the worker still logs after its channel was closed, got until then:\n%s", text)
			}
		})
	}
}

func TestDialTunnelUDP_logsEmptyFrameAsDebug(t *testing.T) {
	rec := &logRecorder{}
	sock, gateway := dialUDPGateway(t, WithLogger(rec.logger()))

	sendFrame(t, gateway, connStateResFrame())
	awaitService(t, sock, ConnStateResService)
	before := len(rec.records(t))

	sendFrame(t, gateway, nil)
	sendFrame(t, gateway, connStateResFrame())
	awaitService(t, sock, ConnStateResService)

	rec.assertOnlyDebug(t)
	if added := len(rec.records(t)) - before; added != 1 {
		t.Errorf("expected one message about the empty frame, got %d:\n%s", added, rec.text())
	}
}

func TestWithLogger_keepsFieldsOfLogger(t *testing.T) {
	for _, network := range tunnelNetworks {
		t.Run(network, func(t *testing.T) {
			rec := &logRecorder{}
			logger := rec.logger().With("server", "gateway.example:3671")
			sock, gateway := dialGateway(t, network, WithLogger(logger))

			sendFrame(t, gateway, undecodableFrame())
			sendFrame(t, gateway, connStateResFrame())
			awaitService(t, sock, ConnStateResService)

			rec.singleWarning(t)
			for _, record := range rec.records(t) {
				if record["server"] != "gateway.example:3671" {
					t.Errorf("message without the field of its logger: %v", record)
				}
			}
		})
	}
}

func TestWithLogger_separatesSockets(t *testing.T) {
	for _, network := range tunnelNetworks {
		t.Run(network, func(t *testing.T) {
			disturbed, quiet := &logRecorder{}, &logRecorder{}
			disturbedSock, disturbedGateway := dialGateway(t, network, WithLogger(disturbed.logger()))
			quietSock, quietGateway := dialGateway(t, network, WithLogger(quiet.logger()))

			sendFrame(t, disturbedGateway, undecodableFrame())
			sendFrame(t, disturbedGateway, connStateResFrame())
			awaitService(t, disturbedSock, ConnStateResService)
			sendFrame(t, quietGateway, connStateResFrame())
			awaitService(t, quietSock, ConnStateResService)

			disturbed.singleWarning(t)
			quiet.assertOnlyDebug(t)
		})
	}
}

func TestDialTunnel_silentWithoutLogger(t *testing.T) {
	tests := []struct {
		name string
		opts []SocketOption
	}{
		{"no option", nil},
		{"nil logger", []SocketOption{WithLogger(nil)}},
	}
	for _, network := range tunnelNetworks {
		for _, tt := range tests {
			t.Run(network+" "+tt.name, func(t *testing.T) {
				rec := recordDefaultLog(t)
				sock, gateway := dialGateway(t, network, tt.opts...)

				sendFrame(t, gateway, undecodableFrame())
				sendFrame(t, gateway, connStateResFrame())
				awaitService(t, sock, ConnStateResService)
				if err := sock.Close(); err != nil {
					t.Fatal(err)
				}
				awaitClosed(t, sock)

				if text := rec.text(); text != "" {
					t.Errorf("unexpected output on the default logger:\n%s", text)
				}
			})
		}
	}
}

func TestDialTunnel_logsNoTelegramContents(t *testing.T) {
	validLength := byte(len(telegramPayload) + 1)
	for _, network := range tunnelNetworks {
		t.Run(network, func(t *testing.T) {
			rec := &logRecorder{}
			sock, gateway := dialGateway(t, network, WithLogger(rec.logger()))

			sendFrame(t, gateway, tunnelReqFrame(validLength))
			awaitService(t, sock, TunnelReqService)
			sendFrame(t, gateway, tunnelReqFrame(200))
			sendFrame(t, gateway, connStateResFrame())
			awaitService(t, sock, ConnStateResService)

			rec.singleWarning(t)
			assertNoTelegramContents(t, rec.text())
		})
	}
}

// The invalid address ends both calls before they join a multicast group.
func TestListenRouter_acceptsLogger(t *testing.T) {
	const withoutPort = "127.0.0.1"
	logger := slog.New(slog.DiscardHandler)

	if _, err := ListenRouter(withoutPort, WithLogger(logger)); err == nil {
		t.Error("ListenRouter: expected an error")
	}
	if _, err := ListenRouterOnInterface(nil, withoutPort, false, WithLogger(logger)); err == nil {
		t.Error("ListenRouterOnInterface: expected an error")
	}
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
	group := &net.UDPAddr{IP: net.IPv4(239, 255, 77, 11)}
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

func TestListenRouter_logsOnItsLogger(t *testing.T) {
	loopback := loopbackInterface(t)
	tests := []struct {
		name   string
		ifi    *net.Interface
		listen func(address string, opts ...SocketOption) (*RouterSocket, error)
	}{
		{"ListenRouter", nil, ListenRouter},
		{"ListenRouterOnInterface", loopback, func(address string, opts ...SocketOption) (*RouterSocket, error) {
			return ListenRouterOnInterface(loopback, address, true, opts...)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			address := joinableAddress(t, tt.ifi)
			rec := &logRecorder{}
			sock, err := tt.listen(address, WithLogger(rec.logger()))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = sock.Close() })

			opened := slices.ContainsFunc(rec.records(t), func(record logRecord) bool {
				return record["enabled"] != nil
			})
			if !opened {
				t.Errorf("expected a message about the multicast loopback, got:\n%s", rec.text())
			}

			if err := sock.Close(); err != nil {
				t.Fatal(err)
			}
			awaitClosed(t, sock)

			rec.assertOnlyDebug(t)
			closed := slices.ContainsFunc(rec.records(t), func(record logRecord) bool {
				reason, _ := record["reason"].(string)
				return strings.Contains(reason, net.ErrClosed.Error())
			})
			if !closed {
				t.Errorf("expected a message about the closed socket, got:\n%s", rec.text())
			}
		})
	}
}

// addressForSystemInterface skips the test where the system has no interface for a multicast group,
// for example without a route. The check uses the standard library instead of the code under test,
// so that a defect there fails the test instead of skipping it.
func addressForSystemInterface(t *testing.T) string {
	t.Helper()

	// The system selects a free port, so that no traffic of a real bus arrives.
	group := &net.UDPAddr{IP: net.IPv4(239, 255, 77, 14)}
	conn, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		t.Skipf("the system chooses no interface for a multicast group: %v", err)
	}
	_ = conn.Close()
	return group.String()
}

// assertJoined leaves the group on every interface, because the system does not tell which one it has
// chosen. Leaving fails where the socket is no member.
func assertJoined(t *testing.T, sock *RouterSocket) {
	t.Helper()

	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	conn := ipv4.NewPacketConn(sock.conn)
	joined := slices.ContainsFunc(interfaces, func(ifi net.Interface) bool {
		return conn.LeaveGroup(&ifi, sock.Addr()) == nil
	})
	if !joined {
		t.Errorf("the socket has not joined the group %v on any interface", sock.Addr().IP)
	}
}

func TestListenRouter_startsWithoutInterface(t *testing.T) {
	onInterface := func(loopback bool) func(string) (*RouterSocket, error) {
		return func(address string) (*RouterSocket, error) {
			return ListenRouterOnInterface(nil, address, loopback)
		}
	}
	tests := []struct {
		name         string
		listen       func(address string) (*RouterSocket, error)
		wantLoopback bool
	}{
		{"ListenRouter", func(address string) (*RouterSocket, error) { return ListenRouter(address) }, false},
		{"ListenRouterOnInterface", onInterface(false), false},
		{"ListenRouterOnInterface with multicast loopback", onInterface(true), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sock, err := tt.listen(addressForSystemInterface(t))
			if err != nil {
				t.Fatalf("expected the system to choose an interface, got: %v", err)
			}
			t.Cleanup(func() { _ = sock.Close() })

			loopback, err := ipv4.NewPacketConn(sock.conn).MulticastLoopback()
			if err != nil {
				t.Fatal(err)
			}
			if loopback != tt.wantLoopback {
				t.Errorf("expected the multicast loopback %t, got %t", tt.wantLoopback, loopback)
			}
			assertJoined(t, sock)
		})
	}
}
