package httpserver

import (
	"net"
)

// Option configures a Server.
type Option func(*Server)

// Port sets the TCP port the HTTP server listens on.
func Port(port string) Option {
	return func(s *Server) {
		s.address = net.JoinHostPort("", port)
	}
}
