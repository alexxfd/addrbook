package grpc

import (
	"tools/log"

	"google.golang.org/grpc"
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

	// TODO addrbook: разобраться с conn.WaitForStateChange(ctx context.Context, sourceState connectivity.State) bool - оно тут надо?
	// TODO addrbook: разобраться с устаревшим DialContext (Connect() - experimental, мб просто пинговать готовность - conn.State() == connectivity.Ready ?)
	/*// A blocking dial blocks until the clientConn is ready.
	for {
		s := cc.GetState()
		if s == connectivity.Idle {
			cc.Connect()
		}
		if s == connectivity.Ready {
			return cc, nil
		} else if cc.dopts.copts.FailOnNonTempDialError && s == connectivity.TransientFailure {
			if err = cc.connectionError(); err != nil {
				terr, ok := err.(interface {
					Temporary() bool
				})
				if ok && !terr.Temporary() {
					return nil, err
				}
			}
		}
		if !cc.WaitForStateChange(ctx, s) {
			// ctx got timeout or canceled.
			if err = cc.connectionError(); err != nil && cc.dopts.returnLastError {
				return nil, err
			}
			return nil, ctx.Err()
		}
	}*/

	return conn, nil
}
