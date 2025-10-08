package authenticator

import (
	"context"

	"gateway/src/auth"
	"gateway/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"

	"golang.org/x/sync/errgroup"
)

func New(authClient AuthenticatorClient, abClient AddrbookClient) *impl {
	if authClient == nil {
		log.Fatal("authenticator client cannot be nil")
	}
	if abClient == nil {
		log.Fatal("addressbook client cannot be nil")
	}
	return &impl{authClient: authClient, abClient: abClient}
}

func (i impl) Login(ctx context.Context, login, password string) (types.Token, error) {
	var token types.Token
	err := tracing.SpanWrap(ctx, "authenticator.Login", func(ctx context.Context) (err error) {
		tracing.AddEventToSpan(ctx, "request arguments", map[string]interface{}{"login": login})
		token, err = i.authClient.Login(ctx, login, password)
		return
	})
	return token, err
}

func (i impl) Logout(ctx context.Context) error {
	return tracing.SpanWrap(ctx, "authenticator.Logout", func(ctx context.Context) error {
		tracing.AddEventToSpan(ctx, "request arguments", map[string]interface{}{"login": login})

		token, err := tokenFromContext(ctx)
		if err != nil {
			return err
		}

		if err := i.authClient.Logout(ctx, token); err != nil {
			if errors.Cause(err) == errors.ErrNotFound {
				// Токен не обнаружен
				return nil
			}

			return err
		}

		return nil
	})
}

func (i impl) UserDelete(ctx context.Context, login string) error {
	return tracing.SpanWrap(ctx, "authenticator.UserDelete", func(ctx context.Context) error {
		tracing.AddEventToSpan(ctx, "request arguments", map[string]interface{}{"login": login})

		token, err := tokenFromContext(ctx)
		if err != nil {
			return err
		}

		errgrp, ctx := errgroup.WithContext(ctx)

		errgrp.Go(func() error {
			// Удаление учётной записи пользователя
			return tracing.SpanWrap(ctx, "authenticator.UserDelete.AccountRemove", func(ctx context.Context) error {
				err := i.authClient.UserDelete(ctx, token, login)
				if errors.Is(err, errors.ErrNotFound) {
					// Пользователь не обнаружен
					err = nil
				}

				return err
			})
		})

		errgrp.Go(func() error {
			// Удаление контактов пользователя
			return tracing.SpanWrap(ctx, "authenticator.UserDelete.ContactsRemove", func(ctx context.Context) error {
				err := i.abClient.DeleteUserContacts(ctx, login)
				if errors.Is(err, errors.ErrNotFound) {
					// Пользователь не обнаружен
					err = nil
				}

				return err
			})
		})

		return errgrp.Wait()
	})
}

func (i impl) UserCreate(
	ctx context.Context,
	login, password string,
) error {
	return tracing.SpanWrap(ctx, "authenticator.UserCreate", func(ctx context.Context) error {
		tracing.AddEventToSpan(ctx, "request arguments", map[string]interface{}{"login": login})

		token, err := tokenFromContext(ctx)
		if err == nil {
			err = i.authClient.UserCreate(ctx, token, login, password)
		}
		return err
	})
}

func (i impl) UsersLoginList(ctx context.Context) ([]string, error) {
	var res []string
	err := tracing.SpanWrap(ctx, "authenticator.UsersList", func(ctx context.Context) error {
		token, err := tokenFromContext(ctx)
		if err == nil {
			res, err = i.authClient.UsersLoginList(ctx, token)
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
		UserDelete(ctx context.Context, token types.Token, login string) error
		UserCreate(ctx context.Context, token types.Token, login, password string) error
		UsersLoginList(ctx context.Context, token types.Token) (res []string, err error)
	}

	AddrbookClient interface {
		DeleteUserContacts(ctx context.Context, login string) error
	}

	impl struct {
		authClient AuthenticatorClient
		abClient   AddrbookClient
	}
)
