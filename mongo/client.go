package mongo

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Client struct {
	client *mongo.Client
	db     *mongo.Database
	cfg    Config
}

// New khởi tạo Mongo client + pool + ping kiểm tra kết nối
func New(cfg Config) (*Client, error) {
	timeout := getTimeout(cfg.Timeout)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	opts := options.Client().
		ApplyURI(cfg.URI)

	// 🔥 Connection pool
	if cfg.MaxPoolSize > 0 {
		opts.SetMaxPoolSize(cfg.MaxPoolSize)
	}

	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, err
	}

	// 🔥 Ping DB để đảm bảo kết nối OK
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	c := &Client{
		client: client,
		db:     client.Database(cfg.DB),
		cfg:    cfg,
	}

	c.log("connected to mongo", nil)

	return c, nil
}

// CORE

// Collection trả về collection để repository dùng
func (c *Client) Collection(name string) *mongo.Collection {
	return c.db.Collection(name)
}

// HEALTH & LIFECYCLE

// Ping kiểm tra DB còn sống
func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	return c.client.Ping(ctx, nil)
}

// Close đóng kết nối (graceful shutdown)
func (c *Client) Close(ctx context.Context) error {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	c.log("disconnect mongo", nil)
	return c.client.Disconnect(ctx)
}

// INTERNAL HELPERS

func (c *Client) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.cfg.Timeout <= 0 {
		return context.WithTimeout(ctx, 5*time.Second)
	}
	return context.WithTimeout(ctx, c.cfg.Timeout)
}

func getTimeout(timeout time.Duration) time.Duration {
	if timeout <= 0 {
		return 5 * time.Second
	}
	return timeout
}

func (c *Client) log(msg string, err error) {
	if !c.cfg.EnableLog {
		return
	}

	if err != nil {
		log.Printf("[MONGO][ERROR] %s | err=%v", msg, err)
		return
	}

	log.Printf("[MONGO] %s", msg)
}