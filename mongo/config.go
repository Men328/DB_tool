package mongo

import "time"

type Config struct {
    URI         string
    DB          string
    Timeout     time.Duration
    MaxPoolSize uint64
    EnableLog   bool
}