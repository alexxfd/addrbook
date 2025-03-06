package grpc

import (
	"context"
	"fmt"
	"net"

	"tools/log"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

// TODO addrbook: продумать преобразование grpc-ошибок в обычные и обратно
// TODO addrbook: вкрячить метрики
// TODO addrbook: ? добавить миддлварь с преобразованием внутренних ошибок в grpc ?
func RunService(
	ctx context.Context,
	servicePort uint16,
	handler Handler,
	errgrp *errgroup.Group,
	opts ...ServerOption,
) {
	var cfg serverConfig

	// TODO addrbook: вкрячить миддлвари с логгированием (настройка логгера: выставление traceID/spanID/operationID)
	cfg.unaryInterceptors = append(cfg.unaryInterceptors, ObservabilityUnaryServerMiddleware())
	cfg.streamInterceptors = append(cfg.streamInterceptors, ObservabilityStreamServerMiddleware())

	for _, opt := range opts {
		opt.serverOption(&cfg)
	}

	srv := grpc.NewServer(cfg.options()...)
	srv.RegisterService(handler.Desc, handler.Impl)

	servicePath := fmt.Sprintf(":%d", servicePort)
	log.Infof("starting grpc service at %s...", servicePath)
	lis, err := net.Listen("tcp", servicePath)
	if err != nil {
		log.Fatalf("grpc listening failed: %s", err)
	}

	errgrp.Go(func() error {
		var serverErr error
		if serverErr = srv.Serve(lis); serverErr == nil {
			log.Info("grpc service was stopped")
		} else {
			log.Errorf("grpc serve failed: %s", serverErr)
		}
		return serverErr
	})

	errgrp.Go(func() error {
		<-ctx.Done()
		log.Debug("stopping grpc service...")
		srv.GracefulStop()
		return nil
	})
}

type (
	Handler struct {
		Desc *grpc.ServiceDesc
		Impl interface{}
	}
)
