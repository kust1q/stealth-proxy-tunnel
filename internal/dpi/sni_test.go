package dpi

import (
	"testing"
)

func TestExtractSNI(t *testing.T) {
	// A valid TLS 1.2 ClientHello with SNI "example.com"
	clientHello := []byte{
		0x16, 0x03, 0x01, 0x00, 0x6e, // TLS Handshake (22), Version (3.1), Length (110)
		0x01, 0x00, 0x00, 0x6a, // Handshake Type: ClientHello (1), Length (106)
		0x03, 0x03, // ClientHello Version (TLS 1.2)
		// Random (32 bytes)
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
		0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f,
		0x00,                   // Session ID Length (0)
		0x00, 0x02, 0xc0, 0x2b, // Cipher Suites Length (2), Cipher Suite (TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256)
		0x01, 0x00, // Compression Methods Length (1), Method (null)
		0x00, 0x3d, // Extensions Length (61)
		// Extension: Server Name (type 0, length 16)
		0x00, 0x00, 0x00, 0x10,
		0x00, 0x0e, // Server Name list length (14)
		0x00,       // Server Name Type: host_name (0)
		0x00, 0x0b, // Server Name Length (11)
		'e', 'x', 'a', 'm', 'p', 'l', 'e', '.', 'c', 'o', 'm',
		// Extension: Supported Groups (type 10, length 4) - Dummy just to pad length
		0x00, 0x0a, 0x00, 0x04,
		0x00, 0x02, 0x00, 0x1d,
		// Extension: EC Point Formats (type 11, length 2)
		0x00, 0x0b, 0x00, 0x02,
		0x01, 0x00,
		// Some padding to make up the rest of 61 bytes if needed, but for our test parser,
		// we just need the lengths to match our fabricated packet.
		// Our fabricated packet has extensions length 61.
		// SNI takes 4+16 = 20 bytes.
		// Supported groups = 4+4 = 8 bytes.
		// EC point formats = 4+2 = 6 bytes.
		// 20+8+6 = 34 bytes out of 61. Let's add padding extension (type 21) 27 bytes.
		0x00, 0x15, 0x00, 0x17, // type 21, len 23 -> total 4+23=27 bytes
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, // 25 zeros to make total slice length 115
	}

	sni, err := ExtractSNI(clientHello)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sni != "example.com" {
		t.Errorf("expected SNI 'example.com', got '%s'", sni)
	}
}

func TestExtractSNI_NotTLS(t *testing.T) {
	data := []byte("GET / HTTP/1.1\r\nHost: example.com\r\n\r\n")
	_, err := ExtractSNI(data)
	if err != ErrNotTLS {
		t.Errorf("expected ErrNotTLS, got %v", err)
	}
}

func TestExtractSNI_Incomplete(t *testing.T) {
	// A valid TLS 1.2 ClientHello with SNI "example.com" but truncated
	clientHello := []byte{
		0x16, 0x03, 0x01, 0x00, 0x6e, // TLS Handshake (22), Version (3.1), Length (110)
		0x01, 0x00, 0x00, 0x6a, // Handshake Type: ClientHello (1), Length (106)
		0x03, 0x03, // ClientHello Version (TLS 1.2)
	}

	_, err := ExtractSNI(clientHello)
	if err != ErrIncomplete {
		t.Errorf("expected ErrIncomplete, got %v", err)
	}
}
