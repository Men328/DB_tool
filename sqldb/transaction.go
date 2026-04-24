package sqldb

import "context"

func WithTx(ctx context.Context, db DB, fn func(tx Tx) error) error {
    tx, err := db.BeginTx(ctx)
    if err != nil {
        return err
    }

    if err := fn(tx); err != nil {
        _ = tx.Rollback()
        return err
    }

    return tx.Commit()
}