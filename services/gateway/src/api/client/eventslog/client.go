package eventslog

import (
	"context"
	"crypto/tls"
	"io"
	"time"

	"gateway/src/types"

	"api/generated/grpc/eventslog"
	"tools/errors"
	"tools/infrastructure/grpc"
	toolsTypes "tools/types"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func New(ctx context.Context, host string, tlsCfg *tls.Config) (*Client, error) {
	opts := append(make([]grpc.ClientOption, 0, 2), grpc.WithErrorConvert())

	if tlsCfg != nil {
		opts = append(opts, grpc.WithTLS(tlsCfg))
	} else {
		opts = append(opts, grpc.WithInsecure())
	}

	grpcClient, err := grpc.GetClient(host, opts...)
	if err != nil {
		return nil, err
	}

	if err := grpc.WaitForClientReady(ctx, grpcClient); err != nil {
		grpcClient.Close()
		return nil, err
	}

	return &Client{
		client: eventslog.NewEventsLogClient(grpcClient),
		closer: grpcClient,
	}, nil
}

func (impl Client) GetEventsLog(
	ctx context.Context,
	login string,
	firstEventTs *time.Time,
	eventsCount uint64,
) ([]types.EventDTO, error) {
	req := &eventslog.EventsLogRequest{Login: login, EventsCount: eventsCount}
	if firstEventTs != nil {
		req.FirstEventTs = timestamppb.New(*firstEventTs)
	}
	resp, err := impl.client.GetEventsLog(ctx, req)
	if err != nil {
		return nil, err
	}

	respEvents := resp.GetEvents()
	res := make([]types.EventDTO, 0, len(respEvents))
	for _, ev := range respEvents {
		switch evDTO, err := eventToDTO(ev); err {
		case nil:
			res = append(res, evDTO)
		default:
			return nil, err
		}
	}

	return res, err
}

func (impl Client) Close() error {
	return impl.closer.Close()
}

func eventToDTO(ev *eventslog.Event) (res types.EventDTO, err error) {
	res = types.EventDTO{
		UserLogin: ev.GetUserLogin(),
		Ts:        ev.GetTs().AsTime(),
	}

	if b := ev.GetContactId(); len(b) > 0 {
		if res.ContactID, err = toolsTypes.ParseUUIDBytes(b); err != nil {
			err = errors.Wrap(err, "parse contact ID")
			return
		}
	}

	if res.EventID, err = toolsTypes.ParseUUIDBytes(ev.GetEventId()); err != nil {
		err = errors.Wrap(err, "parse event ID")
		return
	}

	switch ev.GetAction() {
	case eventslog.Event_UserCreated:
		res.Action = types.ActionUserCreated
	case eventslog.Event_UserDeleted:
		res.Action = types.ActionUserDeleted
	case eventslog.Event_UserLoggedIn:
		res.Action = types.ActionUserLogin
	case eventslog.Event_UserLoggedOut:
		res.Action = types.ActionUserLogout
	case eventslog.Event_ContactCreated:
		res.Action = types.ActionContactCreated
	case eventslog.Event_ContactDeleted:
		res.Action = types.ActionContactDeleted
	case eventslog.Event_ContactUpdated:
		res.Action = types.ActionContactUpdated
	}

	return
}

type (
	Client struct {
		client eventslog.EventsLogClient
		closer io.Closer
	}
)
