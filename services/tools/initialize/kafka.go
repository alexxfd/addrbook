package initialize

import (
	"errors"

	"tools/infrastructure/kafka"
)

func (cfg KafkaConfig) InitProducer() (*kafka.Producer, error) {
	// TODO addrbook: запилить опции
	return kafka.NewProducer(cfg.Hosts)
}

// func (cfg *KafkaConfig) InitConsumerGroup() (*kafka.ConsumerGroup, error) {
// 	// TODO addrbook: запилить
// 	return errors.New("not implemented")
// }

type (
	KafkaConfig struct {
		Hosts []string `json:"hosts" yaml:"hosts"`

		ConsumerGroup string `json:"consumer_group" yaml:"consumer_group"`
	}
)
