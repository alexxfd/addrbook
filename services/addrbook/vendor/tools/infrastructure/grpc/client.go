package grpc

import (
	"context"

	"tools/log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
)

// TODO addrbook: вкрячить метрики
func GetClient(host string, opts ...ClientOption) (*grpc.ClientConn, error) {
	var cfg clientConfig

	cfg.unaryInterceptors = append(cfg.unaryInterceptors, ObservabilityUnaryClientMiddleware())
	cfg.streamInterceptors = append(cfg.streamInterceptors, ObservabilityStreamClientMiddleware())

	for _, opt := range opts {
		opt.clientOption(&cfg)
	}

	conn, err := grpc.NewClient(host, cfg.options()...)
	if err != nil {
		log.Errorf("unable to establish grpc-connect to %s because of %s", host, err.Error())
		return nil, err
	}

	return conn, nil
}

func WaitForClientReady(ctx context.Context, conn *grpc.ClientConn) (err error) {
	for err = ctx.Err(); err == nil; {
		switch state := conn.GetState(); state {
		case connectivity.Idle:
			conn.Connect()
		case connectivity.Ready:
			return nil
		default:
			if !conn.WaitForStateChange(ctx, state) {
				err = ctx.Err()
			}
		}
	}

	return
}
