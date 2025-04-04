package kafka

import (
	kf "tools/infrastructure/kafka"
)

func New(p *NativeProducer) *Producer {
	return &Producer{producer: p}
}

type (
	NativeProducer = kf.Producer

	Producer struct {
		producer *NativeProducer
	}
)
