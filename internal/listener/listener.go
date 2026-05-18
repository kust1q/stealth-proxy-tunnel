package listener

import (
	"context"
	"errors"
	"net"
	"sync"
)

// HandlerFunc defines the signature for a connection handler.
type HandlerFunc func(ctx context.Context, conn net.Conn)

// Server represents a TCP server that accepts connections.
type Server struct {
	Handler HandlerFunc
}

// Serve accepts incoming connections on the listener and handles them in new goroutines.
func (s *Server) Serve(ctx context.Context, l net.Listener) error {
	var wg sync.WaitGroup

	go func() {
		<-ctx.Done()
		l.Close()
	}()

	for {
		conn, err := l.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				wg.Wait()
				return nil
			}

			select {
			case <-ctx.Done():
				wg.Wait()
				return nil
			default:
				return err
			}
		}

		if s.Handler != nil {
			wg.Add(1)
			go func(c net.Conn) {
				defer wg.Done()
				s.Handler(ctx, c)
			}(conn)
		} else {
			conn.Close()
		}
	}
}

// ListenAndServe starts a TCP listener on the given address and serves connections.
func (s *Server) ListenAndServe(ctx context.Context, addr string) error {
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer l.Close()
	return s.Serve(ctx, l)
}
