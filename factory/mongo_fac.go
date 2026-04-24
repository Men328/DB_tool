package factory

import "github.com/DB_tool/DB/mongo"

func NewMongo(cfg mongo.Config) (*mongo.Client, error) {
    return mongo.New(cfg)
}