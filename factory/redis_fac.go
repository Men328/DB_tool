package factory

import "github.com/DB_tool/DB/redis"

func NewRedis(cfg redis.Config) *redis.Client {
    return redis.New(cfg)
}