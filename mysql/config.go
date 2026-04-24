package mysql

import "time"

type Config struct {
    DSN string

    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration

    PingTimeout time.Duration
    QueryTimeout time.Duration

    EnableLog bool
}