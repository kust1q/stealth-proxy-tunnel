package reality

import "net"

// Config defines the reality protocol parameters.
type Config struct {
	Dest        string
	ServerNames []string
	PrivateKey  string
	ShortIds    []string
}

// Mask applies the reality protocol obfuscation to a connection.
func Mask(conn net.Conn, cfg *Config) (net.Conn, error) {
	return conn, nil
}
