package redis

// Option configures a Redis client.
type Option func(*Redis)

// PoolSize sets the maximum number of connections in the pool.
func PoolSize(size int) Option {
	return func(r *Redis) {
		r.poolSize = size
	}
}
