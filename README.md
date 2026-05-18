# Stealth Proxy Tunnel
A high-performance L4/L7 stealth proxy tunnel designed for smart traffic routing and DPI bypass, built with GO.

# Technologies
[![Go](https://img.shields.io/badge/-Go-464646?style=flat-square&logo=go)](https://go.dev/)
[![Docker](https://img.shields.io/badge/-Docker-464646?style=flat-square&logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## Tech Stack

### Languages & Core
- **Programming Language**: Go 1.22+
- **Memory Management**: Native `sync.Pool` for zero-allocation byte streaming
- **Networking**: Pure Go standard library `net` package with custom I/O buffering

### Features
- **DPI Bypass Engine**: Custom raw byte parser (SNI extraction from TLS ClientHello) avoiding heavy dependencies like `gopacket` or CGO.
- **Transport Protocols**: VLESS and Reality protocol structure for masked tunneling.
- **Smart Routing**: Dynamic upstream dialing based on inspected SNI, with fallback capabilities.

### Infrastructure
- **CI/CD**: GitHub Actions for automated testing and builds

## Project Structure

```
stealth-proxy-tunnel/
├── cmd/
│   └── proxy/                     # Main entrypoint
│       └── main.go
├── internal/
│   ├── dpi/                       # Pure Go Deep Packet Inspection (SNI Extraction)
│   ├── listener/                  # TCP/UDP connection handlers
│   ├── pool/                      # Centralized sync.Pool for byte buffers
│   ├── transport/                 # Transport protocol handlers
│   │   ├── reality/               # Reality protocol skeleton
│   │   └── vless/                 # VLESS request parser
│   └── tunnel/                    # Bidirectional I/O Relay
├── .github/
│   └── workflows/
│       └── ci.yml                 # GitHub Actions CI pipeline
├── go.mod
└── README.md
```

## Quick Start

### Requirements

- Go 1.22+

### Build and Run

1. Build the binary:
```bash
go build -o proxy cmd/proxy/main.go
```

2. Run the proxy server:
```bash
./proxy -listen=":8080" -fallback="example.com:443"
```

## Architecture

The project follows a modular architecture optimized for low-latency network proxying:

```
Client → TCP Listener (Graceful Shutdown)
             ↓
         DPI Engine (Peek Stream)
             ├─ Extracts SNI → Dial Target
             └─ Fails/No SNI → Dial Fallback
             ↓
        Bidirectional Tunnel (Relay)
        [Uses sync.Pool for io.CopyBuffer]
             ↓
          Upstream
```

### Key Optimizations

1. **Zero-Copy Peeking**: The DPI engine inspects the initial TLS ClientHello without consuming bytes from the underlying TCP stream, using `io.MultiReader` to reconstruct the stream transparently.
2. **Goroutine Lifecycle Management**: Strict `sync.WaitGroup` management in the `Relay` ensures no goroutines leak when clients or upstream servers drop connections.
3. **Memory Pooling**: A global `sync.Pool` handles all 32KB copy buffers, drastically reducing GC pressure under heavy concurrent load.

## License

This project is licensed under the [MIT License](LICENSE).
