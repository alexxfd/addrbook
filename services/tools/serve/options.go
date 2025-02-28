package serve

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
	res.dialOptionValue = grpc.WithTransportCredentials(creds)
	res.serverOptionValue = grpc.Creds(creds)
	return res
}

func (s serverOptionImpl) serverOption() grpc.ServerOption {
	return s.serverOptionValue
}

func (c clientOptionImpl) dialOption() grpc.DialOption {
	return c.dialOptionValue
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
		serverOptionValue grpc.ServerOption
	}

	clientOptionImpl struct {
		dialOptionValue grpc.DialOption
	}
)
