package authenticator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"authenticator/src/types"

	"tools/errors"
	"tools/log"
	"tools/observability/tracing"
)

func New(db DatabaseAdapter, adminToken string) *Authenticator {
	return &Authenticator{db: db, adminToken: adminToken}
}

func (auth Authenticator) Login(ctx context.Context, login, password string) (string, error) {
	var token types.UUID

	err := tracing.SpanWrap(ctx, "authenticator.Login", func(ctx context.Context) error {
		var err error
		token, err = auth.db.CreateToken(ctx, login, getHash(password))

		if errors.Is(err, errors.ErrNotFound) {
			return errors.ErrAccessDenied
		}

		return err
	})

	return token.String(), err
}

func (auth Authenticator) Logout(ctx context.Context, tokenStr string) error {
	return tracing.SpanWrap(ctx, "authenticator.Logout", func(ctx context.Context) error {
		token, err := types.ParseUUIDString(tokenStr)
		if err != nil {
			return err
		}

		err = auth.db.DeleteToken(ctx, token)

		if errors.Is(err, errors.ErrNotFound) {
			log.Warnf("trying logout unexisted token: %s", token)
			tracing.AddEventToSpan(ctx, "unexisted token", map[string]interface{}{"token": token})
			err = nil
		}

		return err
	})
}

func (auth Authenticator) UserCreate(ctx context.Context, authToken, login, password string) error {
	return tracing.SpanWrap(ctx, "authenticator.UserCreate", func(ctx context.Context) error {
		if err := auth.validateAuthToken(authToken); err != nil {
			return err
		}

		return auth.db.CreateUser(ctx, login, getHash(password))
	})
}

func (auth Authenticator) UsersLoginList(ctx context.Context, authToken string) (logins []string, err error) {
	err = tracing.SpanWrap(ctx, "authenticator.UserLoginList", func(ctx context.Context) error {
		var err error
		if err = auth.validateAuthToken(authToken); err == nil {
			logins, err = auth.db.UsersLoginList(ctx)
		}

		return err
	})

	return
}

func (auth Authenticator) UserDelete(ctx context.Context, authToken string, login string) error {
	return tracing.SpanWrap(ctx, "authenticator.UserDelete", func(ctx context.Context) error {
		if err := auth.validateAuthToken(authToken); err != nil {
			return err
		}

		err := auth.db.DeleteUser(ctx, login)

		if errors.Is(err, errors.ErrNotFound) {
			log.Warnf("unexisted user: %s", login)
			tracing.AddEventToSpan(ctx, "unexisted user", map[string]interface{}{"login": login})
			err = nil
		}

		return err
	})
}

func (auth Authenticator) GetLoginByToken(ctx context.Context, token string) (string, error) {
	var login string
	err := tracing.SpanWrap(ctx, "authenticator.UserIDByToken", func(ctx context.Context) error {
		var tokenUUID types.UUID

		if err := tokenUUID.UnmarshalText([]byte(token)); err != nil {
			tracing.AddErrorToSpan(ctx, errors.Wrap(err, "parse token"), map[string]interface{}{"token": token})
			return errors.Wrap(errors.ErrInvalidArgument, "token")
		}

		var err error
		login, err = auth.db.GetLoginByToken(ctx, tokenUUID)
		return err
	})

	return login, err
}

func (auth Authenticator) validateAuthToken(token string) error {
	if token != auth.adminToken {
		return errors.ErrAccessDenied
	}

	return nil
}

func getHash(s string) string {
	h := sha256.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

type (
	Authenticator struct {
		db DatabaseAdapter

		adminToken string
	}

	DatabaseAdapter interface {
		CreateToken(ctx context.Context, login, password string) (token types.UUID, err error)
		DeleteToken(ctx context.Context, token types.UUID) error
		CreateUser(ctx context.Context, login, password string) error
		DeleteUser(ctx context.Context, login string) error
		UsersLoginList(ctx context.Context) (logins []string, err error)
		GetLoginByToken(ctx context.Context, token types.UUID) (login string, err error)
	}
)
