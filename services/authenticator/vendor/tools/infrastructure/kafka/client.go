package kafka

import (
	"github.com/IBM/sarama"
)

func NewClient(addrs []string, opts ...ClientOpt) (Client, error) {
	var cfg *sarama.Config

	if len(opts) > 0 {
		cfg = new(sarama.Config)

		for _, opt := range opts {
			opt(cfg)
		}
	}

	return sarama.NewClient(addrs, cfg)
}

// TODO addrbook: допилить опции (как минимум, TLS и аутентификацию)

type (
	Client = sarama.Client

	ClientOpt func(*sarama.Config)
)
