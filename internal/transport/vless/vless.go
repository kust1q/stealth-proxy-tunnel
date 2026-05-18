package vless

import (
	"encoding/binary"
	"errors"
	"io"
)

var (
	ErrInvalidVersion = errors.New("invalid VLESS version")
	ErrShortRead      = errors.New("short read of VLESS header")
)

// Request represents a parsed VLESS request header.
type Request struct {
	Version byte
	UUID    [16]byte
	Address string
	Port    uint16
}

// ParseRequest reads and decodes a VLESS request header from the provided reader.
func ParseRequest(r io.Reader) (*Request, error) {
	var header [18]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}

	if header[0] != 0 {
		return nil, ErrInvalidVersion
	}

	req := &Request{
		Version: header[0],
	}
	copy(req.UUID[:], header[1:17])

	addrLen := int(header[17])
	if addrLen > 0 {
		addrBuf := make([]byte, addrLen)
		if _, err := io.ReadFull(r, addrBuf); err != nil {
			return nil, err
		}
		req.Address = string(addrBuf)
	}

	var portBuf [2]byte
	if _, err := io.ReadFull(r, portBuf[:]); err != nil {
		return nil, err
	}
	req.Port = binary.BigEndian.Uint16(portBuf[:])

	return req, nil
}
