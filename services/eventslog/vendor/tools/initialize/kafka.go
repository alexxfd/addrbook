package initialize

import (
	"tools/infrastructure/kafka"
)

func (cfg KafkaConfig) InitProducer() (*kafka.Producer, error) {
	var opts []kafka.Option

	if cfgTls := cfg.Tls.TlsConfig(); cfgTls != nil {
		opts = append(opts, kafka.WithTLS(cfgTls))
	}

	if cfg.Auth != nil {
		opts = append(opts, kafka.WithPlainAuthentication(cfg.Auth.Username, cfg.Auth.Password))
	}

	return kafka.NewProducer(cfg.Hosts, opts...)
}

func (cfg *KafkaConfig) InitConsumerGroup() (*kafka.ConsumerGroup, error) {
	var opts []kafka.Option

	if cfgTls := cfg.Tls.TlsConfig(); cfgTls != nil {
		opts = append(opts, kafka.WithTLS(cfgTls))
	}

	if cfg.Auth != nil {
		opts = append(opts, kafka.WithPlainAuthentication(cfg.Auth.Username, cfg.Auth.Password))
	}

	return kafka.NewConsumerGroup(cfg.Hosts, cfg.ConsumerGroup, opts...)
}

type (
	KafkaConfig struct {
		Hosts []string `json:"hosts" yaml:"hosts"`

		ConsumerGroup string `json:"consumer_group" yaml:"consumer_group,omitempty"`

		Tls  *TlsClientConfig `json:"tls,omitempty" yaml:"tls,omitempty"`
		Auth *Auth            `json:"auth,omitempty" yaml:"auth,omitempty"`
	}
)
