package sqldb

import "context"

type Rows interface {
    Next() bool
    Scan(dest ...any) error
    Close() error
}

type Row interface {
    Scan(dest ...any) error
}

type Result interface {
    LastInsertId() (int64, error)
    RowsAffected() (int64, error)
}

type Tx interface {
    Commit() error
    Rollback() error
}

type DB interface {
    Query(ctx context.Context, query string, args ...any) (Rows, error)
    QueryRow(ctx context.Context, query string, args ...any) Row
    Exec(ctx context.Context, query string, args ...any) (Result, error)
    BeginTx(ctx context.Context) (Tx, error)
}