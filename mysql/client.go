package mysql

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/Men328/DB_tool/sqldb"
)

type Client struct {
	db  *sql.DB
	cfg Config
}

// New tạo MySQL client + setup connection pool + ping DB
func New(cfg Config) (*Client, error) {
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, err
	}

	// 🔥 Connection Pool config
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}

	client := &Client{
		db:  db,
		cfg: cfg,
	}

	// 🔥 Ping DB khi start
	timeout := cfg.PingTimeout
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return client, nil
}

// CORE METHODS

func (c *Client) Query(ctx context.Context, query string, args ...any) (sqldb.Rows, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	start := time.Now()
	rows, err := c.db.QueryContext(ctx, query, args...)
	c.log(query, args, time.Since(start), err)

	return rows, err
}

func (c *Client) QueryRow(ctx context.Context, query string, args ...any) sqldb.Row {
	ctx, _ = c.withTimeout(ctx)

	start := time.Now()
	row := c.db.QueryRowContext(ctx, query, args...)
	c.log(query, args, time.Since(start), nil)

	return row
}

func (c *Client) Exec(ctx context.Context, query string, args ...any) (sqldb.Result, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	start := time.Now()
	res, err := c.db.ExecContext(ctx, query, args...)
	c.log(query, args, time.Since(start), err)

	return res, err
}

func (c *Client) BeginTx(ctx context.Context) (sqldb.Tx, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	return c.db.BeginTx(ctx, nil)
}

// HEALTH & LIFECYCLE

func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	return c.db.PingContext(ctx)
}

func (c *Client) Close() error {
	return c.db.Close()
}

// INTERNAL HELPERS

func (c *Client) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.cfg.QueryTimeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, c.cfg.QueryTimeout)
}

func (c *Client) log(query string, args []any, duration time.Duration, err error) {
	if !c.cfg.EnableLog {
		return
	}

	if err != nil {
		log.Printf("[DB][ERROR] %s | args=%v | %v | err=%v", query, args, duration, err)
		return
	}

	if duration > 500*time.Millisecond {
		log.Printf("[DB][SLOW] %s | %v", query, duration)
		return
	}

	log.Printf("[DB] %s | %v", query, duration)
}