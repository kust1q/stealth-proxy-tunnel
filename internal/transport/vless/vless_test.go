package vless

import (
	"bytes"
	"testing"
)

func TestParseRequest(t *testing.T) {
	// Valid request:
	// Version: 0
	// UUID: 16 bytes (0x01..0x10)
	// AddrLen: 11 ("example.com")
	// Addr: "example.com"
	// Port: 443 (0x01, 0xbb)
	reqBytes := []byte{
		0, // Version
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, // UUID
		11, // AddrLen
		'e', 'x', 'a', 'm', 'p', 'l', 'e', '.', 'c', 'o', 'm', // Address
		0x01, 0xbb, // Port 443
	}

	r := bytes.NewReader(reqBytes)
	req, err := ParseRequest(r)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if req.Version != 0 {
		t.Errorf("expected version 0, got %d", req.Version)
	}
	expectedUUID := [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	if req.UUID != expectedUUID {
		t.Errorf("expected UUID %v, got %v", expectedUUID, req.UUID)
	}
	if req.Address != "example.com" {
		t.Errorf("expected address 'example.com', got '%s'", req.Address)
	}
	if req.Port != 443 {
		t.Errorf("expected port 443, got %d", req.Port)
	}
}

func TestParseRequest_InvalidVersion(t *testing.T) {
	reqBytes := []byte{
		1, // Invalid Version
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, // UUID
		0,          // AddrLen
		0x01, 0xbb, // Port
	}

	r := bytes.NewReader(reqBytes)
	_, err := ParseRequest(r)
	if err != ErrInvalidVersion {
		t.Errorf("expected ErrInvalidVersion, got %v", err)
	}
}

func TestParseRequest_ShortRead(t *testing.T) {
	reqBytes := []byte{
		0, // Version
		1, 2, 3, 4, 5, // Truncated
	}

	r := bytes.NewReader(reqBytes)
	_, err := ParseRequest(r)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}
