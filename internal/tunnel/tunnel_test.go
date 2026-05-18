package tunnel

import (
	"context"
	"net"
	"sync"
	"testing"
)

func TestRelay(t *testing.T) {
	// Create two in-memory pipes to represent 'left' and 'right' connections
	leftClient, leftServer := net.Pipe()
	rightClient, rightServer := net.Pipe()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Relay between leftServer and rightClient
		Relay(ctx, leftServer, rightClient)
	}()

	// Write to leftClient, expect read from rightServer
	expected := []byte("hello right")
	go func() {
		leftClient.Write(expected)
	}()

	buf := make([]byte, 100)
	n, err := rightServer.Read(buf)
	if err != nil {
		t.Fatalf("failed to read from right server: %v", err)
	}
	if string(buf[:n]) != string(expected) {
		t.Errorf("expected %q, got %q", expected, string(buf[:n]))
	}

	// Write to rightServer, expect read from leftClient
	expectedBack := []byte("hello left")
	go func() {
		rightServer.Write(expectedBack)
	}()

	n, err = leftClient.Read(buf)
	if err != nil {
		t.Fatalf("failed to read from left client: %v", err)
	}
	if string(buf[:n]) != string(expectedBack) {
		t.Errorf("expected %q, got %q", expectedBack, string(buf[:n]))
	}

	// Cancel context to stop relay and wait for goroutine
	cancel()
	wg.Wait()
}
