package factory

import "github.com/Men328/DB_tool/mongo"

func NewMongo(cfg mongo.Config) (*mongo.Client, error) {
    return mongo.New(cfg)
}