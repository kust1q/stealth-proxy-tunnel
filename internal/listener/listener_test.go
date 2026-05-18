package listener

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestServerServeAndCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}

	handlerCalled := make(chan bool, 1)

	srv := &Server{
		Handler: func(ctx context.Context, conn net.Conn) {
			defer conn.Close()
			// read some data to ensure connection is established
			buf := make([]byte, 10)
			_, _ = conn.Read(buf)
			handlerCalled <- true
		},
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ctx, l)
	}()

	// Dial the server
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatalf("failed to dial: %v", err)
	}
	_, _ = conn.Write([]byte("hello"))
	conn.Close()

	// Wait for handler
	select {
	case <-handlerCalled:
		// success
	case <-time.After(1 * time.Second):
		t.Fatal("timeout waiting for handler")
	}

	// Cancel context to stop server
	cancel()

	err = <-errCh
	if err != nil {
		t.Errorf("Expected nil error on context cancel, got %v", err)
	}
}

func TestServerListenAndServeError(t *testing.T) {
	// Try to listen on an invalid address
	srv := &Server{}
	err := srv.ListenAndServe(context.Background(), "invalid-address:-1")
	if err == nil {
		t.Error("Expected error for invalid address, got nil")
	}
}
