package redis

import (
	"context"
	"fmt"
	"time"

	redis "github.com/redis/go-redis/v9"
)

func Connect(host string, opts ...ClientOption) (*Client, error) {
	cfg := config{
		port:           defaultPort,
		connectTimeout: defaultConnectTimeout,
	}

	optsClient := redis.Options{
		Addr: fmt.Sprintf("%s:%d", host, cfg.port),
		DB:   cfg.dbNumber,
	}
	client := redis.NewClient(&optsClient)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.connectTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{client}, nil
}

func WithDatabaseNumber(num int) ClientOption {
	return func(cfg *config) { cfg.dbNumber = num }
}

func WithPort(port uint16) ClientOption {
	return func(cfg *config) { cfg.port = port }
}

func WithConnectTimeout(tm time.Duration) ClientOption {
	return func(cfg *config) { cfg.connectTimeout = tm }
}

type (
	Client struct {
		*redis.Client
	}

	ClientOption func(cfg *config)

	config struct {
		port     uint16
		dbNumber int

		connectTimeout time.Duration
	}
)

const (
	defaultPort uint16 = 6379

	defaultConnectTimeout = time.Second
)
