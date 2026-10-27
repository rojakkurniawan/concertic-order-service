package server

// Option configures a RabbitMQ consumer server.
type Option func(*Server)

// Prefetch sets how many unacknowledged deliveries the server accepts at once.
func Prefetch(count int) Option {
	return func(s *Server) {
		if count > 0 {
			s.prefetch = count
		}
	}
}
