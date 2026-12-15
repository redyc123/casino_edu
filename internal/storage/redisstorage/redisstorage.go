package redisstorage

import (
	"context"
	"github.com/redis/go-redis/v9"
	"time"
)

type Cache struct{ client *redis.Client }

func New(addr string) *Cache {
	return &Cache{redis.NewClient(&redis.Options{Addr: addr, MaxRetries: -1, DialTimeout: 300 * time.Millisecond, ReadTimeout: 300 * time.Millisecond})}
}
func (c *Cache) Get(ctx context.Context, k string) []byte {
	v, _ := c.client.Get(ctx, k).Bytes()
	return v
}
func (c *Cache) Set(ctx context.Context, k string, v []byte, ttl time.Duration) {
	c.client.Set(ctx, k, v, ttl)
}
func (c *Cache) Delete(ctx context.Context, k string) { c.client.Del(ctx, k) }
