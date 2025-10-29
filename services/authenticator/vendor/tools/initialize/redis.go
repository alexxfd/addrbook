package initialize

import (
	"tools/infrastructure/redis"
)

func (cfg RedisConfig) Init() (*redis.Client, error) {
	var opts []redis.ClientOption

	if cfg.Port > 0 {
		opts = append(opts, redis.WithPort(cfg.Port))
	}

	if cfg.DbNumber != 0 {
		opts = append(opts, redis.WithDatabaseNumber(cfg.DbNumber))
	}

	return redis.Connect(cfg.Host, opts...)
}

type (
	RedisConfig struct {
		Host string `json:"host" yaml:"host"`
		Port uint16 `json:"port" yaml:"port"`
		Auth *Auth  `json:"auth,omitempty" yaml:"auth,omitempty"`

		DbNumber int              `json:"database_number" yaml:"database_number"`
		Tls      *TlsClientConfig `json:"tls,omitempty" yaml:"tls,omitempty"`
	}
)
