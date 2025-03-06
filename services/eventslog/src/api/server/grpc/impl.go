package grpc

import (
	"context"
	"crypto/tls"

	"api/generated/grpc/eventslog"
	"tools/infrastructure/grpc"

	"golang.org/x/sync/errgroup"
)

func RunService(
	ctx context.Context,
	servicePort uint16,
	eventsHandler EventsHandler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	opts := append(make([]grpc.ServerOption, 0, 2), grpc.WithErrorConvert())

	if tlsCfg != nil {
		opts = append(opts, grpc.WithTLS(tlsCfg))
	} else {
		opts = append(opts, grpc.WithInsecure())
	}

	handler := grpc.Handler{
		Desc: &eventslog.EventsLog_ServiceDesc,
		Impl: &handlerImpl{handler: eventsHandler},
	}
	grpc.RunService(ctx, servicePort, handler, errgrp, opts...)
}

// TODO addrbook: запилить запуск grpc-сервера аутентификатора
// TODO addrbook: запилить методы сервера

type (
	EventsHandler interface{}

	handlerImpl struct {
		eventslog.UnimplementedEventsLogServer

		handler EventsHandler
	}
)
