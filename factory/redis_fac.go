package factory

import "github.com/Men328/DB_tool/redis"

func NewRedis(cfg redis.Config) *redis.Client {
    return redis.New(cfg)
}