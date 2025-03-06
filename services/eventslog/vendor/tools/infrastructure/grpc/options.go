package grpc

import (
	"crypto/tls"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

func WithErrorConvert() ClientServerOption {
	return &clientServerOptionImpl{
		serverHandler: func(cfg *serverConfig) {
			cfg.unaryInterceptors = append(cfg.unaryInterceptors, ErrorConvUnaryServerMiddleware())
			cfg.streamInterceptors = append(cfg.streamInterceptors, ErrorConvStreamServerMiddleware())
		},
		clientHandler: func(cfg *clientConfig) {
			cfg.unaryInterceptors = append(cfg.unaryInterceptors, ErrorConvUnaryClientMiddleware())
			cfg.streamInterceptors = append(cfg.streamInterceptors, ErrorConvStreamClientMiddleware())
		},
	}
}

func WithInsecure() ClientServerOption {
	return withCreds(insecure.NewCredentials())
}

func WithTLS(tlsCfg *tls.Config) ClientServerOption {
	return withCreds(credentials.NewTLS(tlsCfg))
}

func withCreds(creds credentials.TransportCredentials) ClientServerOption {
	return &clientServerOptionImpl{
		serverHandler: func(cfg *serverConfig) { cfg.transportCredentials = creds },
		clientHandler: func(cfg *clientConfig) { cfg.transportCredentials = creds },
	}
}

func (c clientServerOptionImpl) serverOption(cfg *serverConfig) {
	if c.serverHandler != nil {
		c.serverHandler(cfg)
	}
}

func (c clientServerOptionImpl) clientOption(cfg *clientConfig) {
	if c.clientHandler != nil {
		c.clientHandler(cfg)
	}
}

func (cfg serverConfig) options() (res []grpc.ServerOption) {
	if cfg.transportCredentials != nil {
		res = append(res, grpc.Creds(cfg.transportCredentials))
	}

	if len(cfg.unaryInterceptors) > 0 {
		res = append(res, grpc.ChainUnaryInterceptor(cfg.unaryInterceptors...))
	}

	if len(cfg.streamInterceptors) > 0 {
		res = append(res, grpc.ChainStreamInterceptor(cfg.streamInterceptors...))
	}

	return
}

func (cfg clientConfig) options() (res []grpc.DialOption) {
	if cfg.transportCredentials != nil {
		res = append(res, grpc.WithTransportCredentials(cfg.transportCredentials))
	}

	if len(cfg.unaryInterceptors) > 0 {
		res = append(res, grpc.WithChainUnaryInterceptor(cfg.unaryInterceptors...))
	}

	if len(cfg.streamInterceptors) > 0 {
		res = append(res, grpc.WithChainStreamInterceptor(cfg.streamInterceptors...))
	}

	return
}

type (
	ClientServerOption interface {
		ServerOption
		ClientOption
	}

	ServerOption interface {
		serverOption(cfg *serverConfig)
	}

	ClientOption interface {
		clientOption(cfg *clientConfig)
	}

	clientServerOptionImpl struct {
		serverHandler func(*serverConfig)
		clientHandler func(*clientConfig)
	}

	serverConfig struct {
		transportCredentials credentials.TransportCredentials
		unaryInterceptors    []grpc.UnaryServerInterceptor
		streamInterceptors   []grpc.StreamServerInterceptor
	}

	clientConfig struct {
		transportCredentials credentials.TransportCredentials
		unaryInterceptors    []grpc.UnaryClientInterceptor
		streamInterceptors   []grpc.StreamClientInterceptor
	}
)
