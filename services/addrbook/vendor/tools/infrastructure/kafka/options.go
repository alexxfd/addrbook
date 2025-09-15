package kafka

import (
	"crypto/tls"

	"github.com/IBM/sarama"
)

func WithTLS(tlsCfg *tls.Config) Option {
	return func(cfg *sarama.Config) {
		cfg.Net.TLS.Enable = true
		cfg.Net.TLS.Config = tlsCfg
	}
}

func WithPlainAuthentication(username, password string) Option {
	const authMechanism sarama.SASLMechanism = "PLAIN"

	return func(cfg *sarama.Config) {
		cfg.Net.SASL.Enable = true
		cfg.Net.SASL.Mechanism = authMechanism
		cfg.Net.SASL.Handshake = true
		cfg.Net.SASL.User = username
		cfg.Net.SASL.Password = password
	}
}

type (
	Option func(*sarama.Config)
)
