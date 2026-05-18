package dpi

import (
	"encoding/binary"
	"errors"
)

var (
	ErrNotTLS          = errors.New("not a TLS handshake")
	ErrNotClientHello  = errors.New("not a TLS ClientHello")
	ErrIncomplete      = errors.New("incomplete TLS data")
	ErrNoSNI           = errors.New("no SNI extension found")
	ErrInvalidSNIParse = errors.New("invalid SNI format")
)

// ExtractSNI parses a TLS ClientHello to extract the Server Name Indication (SNI).
func ExtractSNI(data []byte) (string, error) {
	if len(data) < 5 {
		return "", ErrIncomplete
	}

	if data[0] != 0x16 {
		return "", ErrNotTLS
	}

	recordLen := int(binary.BigEndian.Uint16(data[3:5]))
	if len(data) < 5+recordLen {
		return "", ErrIncomplete
	}

	handshakeData := data[5 : 5+recordLen]
	if len(handshakeData) < 4 {
		return "", ErrIncomplete
	}

	if handshakeData[0] != 0x01 {
		return "", ErrNotClientHello
	}

	offset := 1 + 3 + 2 + 32
	if offset >= len(handshakeData) {
		return "", ErrIncomplete
	}

	sessionIDLen := int(handshakeData[offset])
	offset += 1 + sessionIDLen
	if offset >= len(handshakeData) {
		return "", ErrIncomplete
	}

	if offset+2 > len(handshakeData) {
		return "", ErrIncomplete
	}
	cipherSuitesLen := int(binary.BigEndian.Uint16(handshakeData[offset : offset+2]))
	offset += 2 + cipherSuitesLen
	if offset >= len(handshakeData) {
		return "", ErrIncomplete
	}

	if offset+1 > len(handshakeData) {
		return "", ErrIncomplete
	}
	compMethodsLen := int(handshakeData[offset])
	offset += 1 + compMethodsLen
	if offset >= len(handshakeData) {
		return "", ErrNoSNI
	}

	if offset+2 > len(handshakeData) {
		return "", ErrIncomplete
	}
	extensionsLen := int(binary.BigEndian.Uint16(handshakeData[offset : offset+2]))
	offset += 2

	if offset+extensionsLen > len(handshakeData) {
		return "", ErrIncomplete
	}

	extData := handshakeData[offset : offset+extensionsLen]
	extOffset := 0

	for extOffset+4 <= len(extData) {
		extType := binary.BigEndian.Uint16(extData[extOffset : extOffset+2])
		extLen := int(binary.BigEndian.Uint16(extData[extOffset+2 : extOffset+4]))
		extOffset += 4

		if extOffset+extLen > len(extData) {
			return "", ErrInvalidSNIParse
		}

		if extType == 0x0000 {
			sniData := extData[extOffset : extOffset+extLen]
			if len(sniData) < 2 {
				return "", ErrInvalidSNIParse
			}
			listLen := int(binary.BigEndian.Uint16(sniData[0:2]))
			if listLen+2 > len(sniData) {
				return "", ErrInvalidSNIParse
			}

			listOffset := 2
			for listOffset+3 <= len(sniData) {
				nameType := sniData[listOffset]
				nameLen := int(binary.BigEndian.Uint16(sniData[listOffset+1 : listOffset+3]))
				listOffset += 3

				if listOffset+nameLen > len(sniData) {
					return "", ErrInvalidSNIParse
				}

				if nameType == 0 {
					return string(sniData[listOffset : listOffset+nameLen]), nil
				}
				listOffset += nameLen
			}
		}

		extOffset += extLen
	}

	return "", ErrNoSNI
}
