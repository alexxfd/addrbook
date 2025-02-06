package grpc

import (
	"crypto/tls"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

func WithInsecure() ClientServerOption {
	return withCreds(insecure.NewCredentials())
}

func WithTLS(tlsCfg *tls.Config) ClientServerOption {
	return withCreds(credentials.NewTLS(tlsCfg))
}

func withCreds(creds credentials.TransportCredentials) ClientServerOption {
	res := new(clientServerOptionImpl)
	res.dialHandler = grpc.WithTransportCredentials(creds)
	res.srvHandler = grpc.Creds(creds)
	return res
}

func (s serverOptionImpl) serverOption() grpc.ServerOption {
	return s.srvHandler()
}

func (c clientOptionImpl) dialOption() grpc.DialOption {
	return c.dialHandler()
}

type (
	ClientServerOption interface {
		ServerOption
		ClientOption
	}

	ServerOption interface {
		serverOption() grpc.ServerOption
	}

	ClientOption interface {
		dialOption() grpc.DialOption
	}

	clientServerOptionImpl struct {
		serverOptionImpl
		clientOptionImpl
	}

	serverOptionImpl struct {
		srvHandler func() grpc.ServerOption
	}

	clientOptionImpl struct {
		dialHandler func() grpc.DialOption
	}
)
