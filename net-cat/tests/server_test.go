package tests

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"

	"net-cat/internal/server"
)

// startTestServer boots an isolated TCP server on an available OS-assigned port
func startTestServer(t *testing.T) (string, *server.Hub) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start listener: %v", err)
	}
	t.Cleanup(func() { ln.Close() })

	hub := server.NewHub()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			if hub.ClientCount() >= 10 {
				_, _ = conn.Write([]byte("Chat is full.\n"))
				_ = conn.Close()
				continue
			}
			go hub.HandleClient(conn)
		}
	}()

	return ln.Addr().String(), hub
}

// connectNamedClient dials the test server, reads the banner, and submits a username
func connectNamedClient(t *testing.T, addr, name string) (net.Conn, *bufio.Reader) {
	t.Helper()

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("failed to dial server: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	reader := bufio.NewReader(conn)
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	// Read until the "[ENTER YOUR NAME]:" prompt finishes
	buf := make([]byte, 2048)
	n, err := reader.Read(buf)
	if err != nil {
		t.Fatalf("failed to read welcome banner: %v", err)
	}
	banner := string(buf[:n])
	if !strings.Contains(banner, "Welcome to TCP-Chat!") {
		t.Errorf("expected welcome banner, got: %q", banner)
	}

	// Send username
	_, err = conn.Write([]byte(name + "\n"))
	if err != nil {
		t.Fatalf("failed to send username: %v", err)
	}

	return conn, reader
}

// readUntilContains reads incoming data until the expected text appears.
func readUntilContains(t *testing.T, reader *bufio.Reader, expected string) string {
	t.Helper()

	var output strings.Builder

	for {
		line, err := reader.ReadString('\n')
		output.WriteString(line)

		if strings.Contains(output.String(), expected) {
			return output.String()
		}

		if err != nil {
			t.Fatalf("expected %q but received %q: %v", expected, output.String(), err)
		}
	}
}

func TestChatBroadcastHistoryAndDisconnect(t *testing.T) {
	addr, _ := startTestServer(t)

	// 1. Connect Client 1 (Yenlik)
	conn1, reader1 := connectNamedClient(t, addr, "Yenlik")
	time.Sleep(50 * time.Millisecond)

	// Send a valid message and an empty message
	_, _ = conn1.Write([]byte("hello everyone\n"))
	_, _ = conn1.Write([]byte("   \n"))
	time.Sleep(50 * time.Millisecond)

	// 2. Connect Client 2 (Lee) -> should receive Yenlik's past message in history
	conn2, reader2 := connectNamedClient(t, addr, "Lee")
	_ = conn2.SetReadDeadline(time.Now().Add(2 * time.Second))

	historyOutput := readUntilContains(
		t,
		reader2,
		"[Yenlik]:hello everyone",
	)
	if !strings.Contains(historyOutput, "[Yenlik]:hello everyone") {
		t.Errorf("expected Lee to receive Yenlik's history message, got: %q", historyOutput)
	}

	// 3. Lee sends a message -> Yenlik must receive it
	_, _ = conn2.Write([]byte("Hi Yenlik!\n"))
	_ = conn1.SetReadDeadline(time.Now().Add(2 * time.Second))

	received := readUntilContains(
		t,
		reader1,
		"[Lee]:Hi Yenlik!",
	)
	if !strings.Contains(received, "[Lee]:Hi Yenlik!") {
		t.Errorf("expected Yenlik to receive Lee's message, got: %q", received)
	}

	// 4. Lee disconnects -> Yenlik should see leave notice and stay connected
	_ = conn2.Close()
	time.Sleep(50 * time.Millisecond)

	_ = conn1.SetReadDeadline(time.Now().Add(2 * time.Second))
	leaveNotice := readUntilContains(
		t,
		reader1,
		"Lee has left our chat...",
	)
	if !strings.Contains(leaveNotice, "Lee has left our chat...") {
		t.Errorf("expected leave notification, got: %q", leaveNotice)
	}
}

func TestMaxTenConnectionsLimit(t *testing.T) {
	addr, _ := startTestServer(t)

	// Fill all 10 available slots
	for i := 1; i <= 10; i++ {
		connectNamedClient(t, addr, "User"+string(rune('0'+i)))
		time.Sleep(20 * time.Millisecond)
	}

	// Attempt an 11th connection -> should be rejected immediately
	conn11, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn11.Close()

	_ = conn11.SetReadDeadline(time.Now().Add(1 * time.Second))
	buf := make([]byte, 256)
	n, _ := conn11.Read(buf)
	reply := string(buf[:n])

	if strings.Contains(reply, "[ENTER YOUR NAME]:") {
		t.Errorf("11th client should not be allowed into chat, got: %q", reply)
	}
}
