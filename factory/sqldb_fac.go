package factory

import (
    "errors"

    "github.com/Men328/DB_tool/mysql"
    "github.com/Men328/DB_tool/sqldb"
)

type SQLConfig struct {
    Driver string
    DSN    string
}

func NewSQLDB(cfg SQLConfig) (sqldb.DB, error) {
    switch cfg.Driver {
    case "mysql":
        return mysql.New(mysql.Config{DSN: cfg.DSN})
    default:
        return nil, errors.New("unsupported sql driver")
    }
}