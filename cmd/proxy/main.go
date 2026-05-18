package main

import (
	"bytes"
	"context"
	"flag"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/kust1q/stealth-proxy-tunnel/internal/dpi"
	"github.com/kust1q/stealth-proxy-tunnel/internal/listener"
	"github.com/kust1q/stealth-proxy-tunnel/internal/tunnel"
)

type prefixConn struct {
	net.Conn
	r io.Reader
}

func (c *prefixConn) Read(p []byte) (int, error) {
	return c.r.Read(p)
}

func main() {
	listenAddr := flag.String("listen", ":8080", "Address to listen on")
	fallbackAddr := flag.String("fallback", "example.com:443", "Fallback upstream address if no SNI is found")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	handler := func(ctx context.Context, conn net.Conn) {
		buf := make([]byte, 2048)
		n, err := conn.Read(buf)
		if err != nil {
			log.Printf("Failed to read initial bytes from %s: %v", conn.RemoteAddr(), err)
			conn.Close()
			return
		}

		data := buf[:n]
		sni, err := dpi.ExtractSNI(data)
		
		target := *fallbackAddr
		if err == nil && sni != "" {
			log.Printf("Detected SNI: %s from %s", sni, conn.RemoteAddr())
			target = sni + ":443"
		} else {
			log.Printf("No SNI or not TLS from %s, using fallback %s", conn.RemoteAddr(), target)
		}

		upstream, err := net.Dial("tcp", target)
		if err != nil {
			log.Printf("Failed to dial upstream %s: %v", target, err)
			conn.Close()
			return
		}

		clientConn := &prefixConn{
			Conn: conn,
			r:    io.MultiReader(bytes.NewReader(data), conn),
		}

		tunnel.Relay(ctx, clientConn, upstream)
	}

	srv := &listener.Server{
		Handler: handler,
	}

	go func() {
		log.Printf("Starting Stealth Proxy Tunnel on %s", *listenAddr)
		if err := srv.ListenAndServe(ctx, *listenAddr); err != nil {
			log.Printf("Server stopped: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
	cancel()
}
