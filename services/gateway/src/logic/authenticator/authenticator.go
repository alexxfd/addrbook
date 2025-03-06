package authenticator

import (
	"context"

	"gateway/src/auth"
	"gateway/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
)

func New(client AuthenticatorClient) *impl {
	if client == nil {
		log.Fatal("authenticator client cannot be nil")
	}
	return &impl{client: client}
}

// TODO addrbook: ? заиспользоват AddEventToSpan ?
func (i impl) Login(ctx context.Context, login, password string) (types.Token, error) {
	var token types.Token
	err := tracing.SpanWrap(ctx, "authenticator.Login", func(ctx context.Context) (err error) {
		token, err = i.client.Login(ctx, login, password)
		return
	})
	return token, err
}

func (i impl) Logout(ctx context.Context) error {
	return tracing.SpanWrap(ctx, "authenticator.Logout", func(ctx context.Context) error {
		token, err := tokenFromContext(ctx)
		if err != nil {
			return err
		}

		if err := i.client.Logout(ctx, token); err != nil {
			if errors.Cause(err) == errors.ErrNotFound {
				// Токен не обнаружен
				return nil
			}

			return err
		}

		return nil
	})
}

func (i impl) UserDelete(ctx context.Context, userID types.UserID) error {
	return tracing.SpanWrap(ctx, "authenticator.UserDelete", func(ctx context.Context) error {
		token, err := tokenFromContext(ctx)
		if err != nil {
			return err
		}

		if err := i.client.UserDelete(ctx, token, userID); err != nil {
			if errors.Cause(err) == errors.ErrNotFound {
				// Пользователь не обнаружен
				return nil
			}
			return err
		}

		return nil
	})
}

func (i impl) UserCreate(
	ctx context.Context,
	login, password string,
) (types.UserID, error) {
	var userID types.UserID
	err := tracing.SpanWrap(ctx, "authenticator.UserCreate", func(ctx context.Context) error {
		token, err := tokenFromContext(ctx)
		if err == nil {
			userID, err = i.client.UserCreate(ctx, token, login, password)
		}
		return err
	})

	return userID, err
}

func (i impl) UsersLoginList(ctx context.Context) ([]string, error) {
	var res []string
	err := tracing.SpanWrap(ctx, "authenticator.UsersList", func(ctx context.Context) error {
		token, err := tokenFromContext(ctx)
		if err == nil {
			res, err = i.client.UsersLoginList(ctx, token)
		}

		return err
	})

	return res, err
}

func tokenFromContext(ctx context.Context) (token types.Token, err error) {
	if t, ok := auth.FromContext(ctx); ok {
		token = t
	} else {
		err = errors.ErrUnauthenticated
	}

	return
}

type (
	AuthenticatorClient interface {
		Login(ctx context.Context, login, password string) (res types.Token, err error)
		Logout(ctx context.Context, token types.Token) error
		UserDelete(ctx context.Context, token types.Token, userID types.UserID) error
		UserCreate(ctx context.Context, token types.Token, login, password string) (userID types.UserID, err error)
		UsersLoginList(ctx context.Context, token types.Token) (res []string, err error)
	}

	impl struct {
		client AuthenticatorClient
	}
)
