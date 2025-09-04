package eventslog

import (
	"context"
	"time"

	"gateway/src/auth"
	"gateway/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
)

func New(authClient AuthClient, eventslogClient EventslogClient) *impl {
	if authClient == nil {
		log.Fatal("authenticator client cannot be nil")
	}

	if eventslogClient == nil {
		log.Fatal("eventslog client cannot be nil")
	}
	return &impl{authClient: authClient, eventslogClient: eventslogClient}
}

func (i impl) GetEventsLog(
	ctx context.Context,
	firstEventTs *time.Time,
	eventsCount uint64,
) ([]types.EventDTO, error) {
	var res []types.EventDTO

	e := tracing.SpanWrap(ctx, "eventslog.GetEventsLog", func(ctx context.Context) error {
		var (
			login string
			err   error
		)

		if token, ok := auth.FromContext(ctx); ok {
			login, err = i.authClient.GetLoginByToken(ctx, token)
			if err != nil {
				if errors.Is(err, errors.ErrNotFound) {
					err = errors.ErrAccessDenied
				}

				return err
			}
		} else {
			return errors.ErrUnauthenticated
		}

		res, err = i.eventslogClient.GetEventsLog(ctx, login, firstEventTs, eventsCount)
		return err
	})

	return res, e
}

type (
	AuthClient interface {
		GetLoginByToken(context.Context, types.Token) (string, error)
	}

	EventslogClient interface {
		GetEventsLog(
			ctx context.Context,
			login string,
			firstEventTs *time.Time,
			eventsCount uint64,
		) ([]types.EventDTO, error)
	}

	impl struct {
		authClient      AuthClient
		eventslogClient EventslogClient
	}
)
