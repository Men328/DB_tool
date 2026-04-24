package sqldb

import "context"

func Exec(ctx context.Context, db DB, query string, args ...any) error {
    _, err := db.Exec(ctx, query, args...)
    return err
}