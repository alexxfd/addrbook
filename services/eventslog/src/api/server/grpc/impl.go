package grpc

import (
	"context"
	"crypto/tls"
	"time"

	"eventslog/src/types"

	"api/generated/grpc/eventslog"
	"tools/infrastructure/grpc"
	"tools/log"

	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func RunService(
	ctx context.Context,
	servicePort uint16,
	eventsHandler EventsHandler,
	errgrp *errgroup.Group,
	tlsCfg *tls.Config,
) {
	if eventsHandler == nil {
		log.Fatal("eventslog handler cannot be nil")
	}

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

func (srv handlerImpl) GetEventsLog(
	ctx context.Context,
	req *eventslog.EventsLogRequest,
) (*eventslog.EventsLogResponse, error) {
	var firstEventTs *time.Time
	if reqTs := req.GetFirstEventTs(); reqTs != nil {
		ts := reqTs.AsTime()
		firstEventTs = &ts
	}
	eventListDTO, err := srv.handler.GetEventsLog(ctx, req.GetLogin(), firstEventTs, req.GetEventsCount())
	if err != nil {
		return nil, err
	}

	evs := make([]*eventslog.Event, 0, len(eventListDTO))
	for _, evDTO := range eventListDTO {
		ev := &eventslog.Event{
			EventId:   evDTO.EventID[:],
			UserLogin: evDTO.UserLogin,
			ContactId: evDTO.ContactID[:],
			Ts:        timestamppb.New(evDTO.Ts),
		}

		switch evDTO.Action {
		case types.ActionUserCreated:
			ev.Action = eventslog.Event_UserCreated
		case types.ActionUserDeleted:
			ev.Action = eventslog.Event_UserDeleted
		case types.ActionUserLogin:
			ev.Action = eventslog.Event_UserLoggedIn
		case types.ActionUserLogout:
			ev.Action = eventslog.Event_UserLoggedOut
		case types.ActionContactCreated:
			ev.Action = eventslog.Event_ContactCreated
		case types.ActionContactDeleted:
			ev.Action = eventslog.Event_ContactDeleted
		case types.ActionContactUpdated:
			ev.Action = eventslog.Event_ContactUpdated
		default:
			ev.Action = eventslog.Event_Unknown
		}

		evs = append(evs, ev)
	}

	return &eventslog.EventsLogResponse{Events: evs}, nil
}

type (
	EventsHandler interface {
		GetEventsLog(ctx context.Context, login string, firstEventTs *time.Time, eventsCount uint64) ([]types.EventDTO, error)
	}

	handlerImpl struct {
		eventslog.UnimplementedEventsLogServer
		handler EventsHandler
	}
)
