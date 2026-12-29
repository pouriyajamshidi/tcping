package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// The payload carries an escape sequence that clears the screen. The sender
// has to get it back untouched, but it must be printed quoted, or anyone could
// mess with the terminal the server runs in.
func TestListenUDP_EchoesAndPrintsWhatItReceives(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe failed: %v", err)
	}
	defer r.Close()

	original := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = original }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		err := ListenUDP(ctx, "127.0.0.1:0")
		// Closed here so that the reads below end when the server does.
		_ = w.Close()
		done <- err
	}()

	// This line is printed once the port is bound, so nothing sent after it
	// can get lost.
	printed := bufio.NewReader(r)
	line, err := printed.ReadString('\n')
	if err != nil {
		t.Fatalf("the server never said it is listening: %v", err)
	}

	address, found := strings.CutPrefix(line, "Listening for UDP probes on ")
	if !found {
		t.Fatalf("first line = %q, want the address it listens on", line)
	}

	conn, err := net.Dial("udp", strings.TrimSpace(address))
	if err != nil {
		t.Fatalf("failed to dial the server: %v", err)
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("failed to set the deadline: %v", err)
	}

	sent := "\x1b[2J42"
	if _, err := conn.Write([]byte(sent)); err != nil {
		t.Fatalf("failed to send to the server: %v", err)
	}

	reply := make([]byte, maxDatagramSize)
	n, err := conn.Read(reply)
	if err != nil {
		t.Fatalf("the server never echoed anything back: %v", err)
	}

	if string(reply[:n]) != sent {
		t.Errorf("reply = %q, want %q", reply[:n], sent)
	}

	cancel()
	waitForStop(t, done)

	rest, err := io.ReadAll(printed)
	if err != nil {
		t.Fatalf("reading captured output failed: %v", err)
	}

	want := fmt.Sprintf(`Received "\x1b[2J42" (6 bytes) from %s and echoed it back`+"\n", conn.LocalAddr())
	if string(rest) != want {
		t.Errorf("printed\n%q\nwant\n%q", rest, want)
	}
}

func TestListenUDP_FailsOnAnAddressItCannotBind(t *testing.T) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("failed to occupy a UDP port: %v", err)
	}
	defer conn.Close()

	if err := ListenUDP(context.Background(), conn.LocalAddr().String()); err == nil {
		t.Fatal("ListenUDP() error = nil, want an error since the port is already in use")
	}
}
