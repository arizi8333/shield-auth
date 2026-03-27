package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

// NewRedis initializes a new Redis client with the given address and returns it. The client can be used to interact with the Redis server for caching purposes.
func NewRedis(addr string) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: addr,
	})
}
