// Copyright 2026 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package knxnet

import (
	"math/rand"
	"net"
	"testing"
	"time"
)

const unpackTimeout = 2 * time.Second

type unpackResult struct {
	err      error
	panicked interface{}
}

// unpackGuarded reports panics and endless loops as test failures instead of ending the test run.
func unpackGuarded(t *testing.T, frame []byte) error {
	t.Helper()

	done := make(chan unpackResult, 1)
	go func() {
		var res unpackResult
		defer func() {
			res.panicked = recover()
			done <- res
		}()

		var srv Service
		_, res.err = Unpack(frame, &srv)
	}()

	select {
	case res := <-done:
		if res.panicked != nil {
			t.Fatalf("Unpack(% x) panicked: %v", frame, res.panicked)
		}
		return res.err

	case <-time.After(unpackTimeout):
		t.Fatalf("Unpack(% x) did not return", frame)
		return nil
	}
}

func TestUnpack_malformedFrame(t *testing.T) {
	tests := []struct {
		name  string
		frame []byte
	}{
		{"additional info longer than the frame", []byte{6, 16, 5, 0x30, 0, 17, 0x29, 200, 0xbc, 0xe0, 0x10, 1, 0, 1, 1, 0, 0x81}},
		{"application data longer than the frame", []byte{6, 16, 5, 0x30, 0, 17, 0x29, 0, 0xbc, 0xe0, 0x10, 1, 0, 1, 9, 0, 0x81}},
		{"connection response without status", []byte{6, 16, 2, 6, 0, 7, 1}},
		{"connection response without content", []byte{6, 16, 2, 6, 0, 6}},
		{"description block of length zero", []byte{6, 16, 2, 4, 0, 8, 0, 0x55}},
		{"known description block of length one", []byte{6, 16, 2, 4, 0, 8, 1, 3}},
		{"description block longer than the frame", []byte{6, 16, 2, 4, 0, 8, 54, 1}},
		{"services block longer than the frame", []byte{6, 16, 2, 4, 0, 8, 10, 2}},
		{"unparsed description block longer than the frame", []byte{6, 16, 2, 4, 0, 9, 40, 3, 1}},
		{"device information without friendly name", append([]byte{6, 16, 2, 4, 0, 32, 26, 1}, make([]byte, 24)...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The capacity ends with the frame, so that reading beyond it cannot succeed unnoticed.
			exact := tt.frame[:len(tt.frame):len(tt.frame)]
			if err := unpackGuarded(t, exact); err == nil {
				t.Error("expected an error")
			}

			// The sockets read into a larger buffer.
			buffer := make([]byte, 1024)
			copy(buffer, tt.frame)
			if err := unpackGuarded(t, buffer[:len(tt.frame)]); err == nil {
				t.Error("expected an error with a larger buffer")
			}
		})
	}
}

func TestUnpack_shortUnparsedDescriptionBlock(t *testing.T) {
	var srv Service
	if _, err := Unpack([]byte{6, 16, 2, 4, 0, 9, 3, 3, 0x2a}, &srv); err != nil {
		t.Fatal(err)
	}

	blocks := srv.(*DescriptionRes).UnknownBlocks
	if len(blocks) != 1 || len(blocks[0].Data) != 1 || blocks[0].Data[0] != 0x2a {
		t.Errorf("unexpected blocks: %+v", blocks)
	}
}

func TestUnpack_mutatedFrames(t *testing.T) {
	seeds := [][]byte{
		{6, 16, 5, 0x30, 0, 17, 0x29, 0, 0xbc, 0xe0, 0x10, 1, 0, 1, 1, 0, 0x81},
		{6, 16, 4, 0x20, 0, 21, 4, 7, 0, 0, 0x29, 0, 0xbc, 0xe0, 0x10, 1, 0, 1, 1, 0, 0x81},
		{6, 16, 5, 0x31, 0, 10, 4, 0, 0, 1},
		{6, 16, 5, 0x32, 0, 12, 6, 0, 0, 50, 0, 0},
		{6, 16, 2, 6, 0, 20, 7, 0, 8, 1, 10, 0, 0, 1, 0x0e, 0x57, 4, 4, 0x10, 1},
		{6, 16, 2, 9, 0, 16, 7, 0, 8, 1, 0, 0, 0, 0, 0, 0},
		append([]byte{6, 16, 2, 4, 0, 70, 54, 1}, append(make([]byte, 52), 10, 2, 2, 1, 3, 1, 4, 1, 5, 1)...),
		append([]byte{6, 16, 2, 2, 0, 78, 8, 1, 10, 0, 0, 1, 14, 87, 54, 1}, append(make([]byte, 52), 10, 2, 2, 1, 3, 1, 4, 1, 5, 1)...),
	}

	random := rand.New(rand.NewSource(1))
	for i := 0; i < 50000; i++ {
		seed := seeds[random.Intn(len(seeds))]
		frame := append(make([]byte, 0, len(seed)), seed...)
		for n := random.Intn(4); n > 0; n-- {
			frame[4+random.Intn(len(frame)-4)] = byte(random.Intn(256))
		}

		end := 6 + random.Intn(len(frame)-5)
		_ = unpackGuarded(t, frame[:end:end])
	}
}

func TestDialTunnelTCP_closesOnInvalidFrameLength(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte{6, 16, 2, 8, 0, 0})
		time.Sleep(2 * unpackTimeout)
	}()

	sock, err := DialTunnelTCP(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer sock.Close()

	select {
	case _, open := <-sock.Inbound():
		if open {
			t.Error("unexpected service")
		}
	case <-time.After(unpackTimeout):
		t.Error("the socket still waits after an invalid frame length")
	}
}
