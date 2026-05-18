package tunnel

import (
	"context"
	"io"
	"net"
	"sync"

	"github.com/kust1q/stealth-proxy-tunnel/internal/pool"
)

// Relay handles bidirectional data copying between two connections.
func Relay(ctx context.Context, left, right net.Conn) {
	defer left.Close()
	defer right.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		defer right.Close()
		defer left.Close()
		copyBuffer(right, left)
	}()

	go func() {
		defer wg.Done()
		defer left.Close()
		defer right.Close()
		copyBuffer(left, right)
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
	case <-done:
	}
}

func copyBuffer(dst io.Writer, src io.Reader) (int64, error) {
	bufPtr := pool.Get()
	defer pool.Put(bufPtr)

	return io.CopyBuffer(dst, src, *bufPtr)
}
