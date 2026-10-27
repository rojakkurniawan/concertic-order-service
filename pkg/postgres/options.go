package postgres

// Option configures a Postgres connection pool.
type Option func(*Postgres)

// MaxPoolSize sets the maximum number of connections in the pool.
func MaxPoolSize(size int) Option {
	return func(c *Postgres) {
		c.maxPoolSize = size
	}
}

// Timezone sets the PostgreSQL session timezone and timestamp scan location.
func Timezone(timezone string) Option {
	return func(c *Postgres) {
		c.timezone = timezone
	}
}
