package redis

import (
	"tools/infrastructure/redis"
)

func New(client *redis.Client) *Adapter {
	return &Adapter{db: client}
}

// TODO addrbook: запилить методы

type (
	Adapter struct {
		db *redis.Client
	}
)
