package grpc

import (
	"github.com/golang/protobuf/proto"
)

func Marshal(msg proto.Message) ([]byte, error) {
	return proto.Marshal(msg)
}

func Unmarshal(b []byte, msg proto.Message) error {
	return proto.Unmarshal(b, msg)
}
