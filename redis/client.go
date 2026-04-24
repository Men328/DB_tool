package redis

import (
    "context"

    "github.com/redis/go-redis/v9"
)

type Client struct {
    rdb *redis.Client
}

func New(cfg Config) *Client {
    return &Client{
        rdb: redis.NewClient(&redis.Options{
            Addr: cfg.Addr,
        }),
    }
}

func (c *Client) Set(ctx context.Context, key string, value any) error {
    return c.rdb.Set(ctx, key, value, 0).Err()
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
    return c.rdb.Get(ctx, key).Result()
}