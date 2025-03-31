package authenticator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"authenticator/src/types"

	"tools/errors"
	"tools/observability/tracing"
)

func New(db DatabaseAdapter, adminToken string) *Authenticator {
	return &Authenticator{db: db, adminToken: adminToken}
}

// TODO addrbook: заиспользовать AddEventToSpan в составных операциях (если они будут)
// TODO addrbook: реализовать методы
// TODO addrbook: добавить отказоустойчивую (!!!) отправку сообщений в кафку: в events_log - все события, в addrbook - удаление пользака (? отдельной "темой" ?)
// TODO addrbook: добавить "разгребатор" очереди на отправку в кафку (? запилить отдельный "сервис" логики ?)
func (auth Authenticator) Login(ctx context.Context, login, password string) (string, error) {
	var token string

	err := tracing.SpanWrap(ctx, "authenticator.Login", func(ctx context.Context) error {
		var err error
		token, err = auth.db.CreateToken(ctx, login, getHash(password))

		if errors.Is(err, errors.ErrNotFound) {
			return errors.ErrAccessDenied
		}

		return err
	})

	return token, err
}

func (auth Authenticator) Logout(ctx context.Context, token string) error {
	return tracing.SpanWrap(ctx, "authenticator.Logout", func(ctx context.Context) error {
		err := auth.db.DeleteToken(ctx, token)

		if errors.Is(err, errors.ErrNotFound) {
			log.Warnf("trying logout unexisted token: %s", token)
			tracing.AddEventToSpan(ctx, "unexisted token", map[string]interface{}{"token": token})
			err = nil
		}

		return err
	})
}

func (auth Authenticator) UserCreate(ctx context.Context, authToken, login, password string) (types.UserID, error) {
	var id types.UserID

	err := tracing.SpanWrap(ctx, "authenticator.UserCreate", func(ctx context.Context) error {
		var err error

		if err = auth.validateAuthToken(authToken); err != nil {
			id, err = auth.db.UserCreate(ctx, login, getHash(password))
		}

		return err
	})

	return id, err
}

func (auth Authenticator) UsersLoginList(ctx context.Context, authToken string) (logins []string, err error) {
	err = tracing.SpanWrap(ctx, "authenticator.UserLoginList", func(ctx context.Context) error {
		if err := auth.validateAuthToken(authToken); err != nil {
			return err
		}

		return errors.ErrNotImplemented
	})
	return
}

func (auth Authenticator) UserDelete(ctx context.Context, authToken string, userID types.UserID) error {
	return tracing.SpanWrap(ctx, "authenticator.UserDelete", func(ctx context.Context) error {
		if err := auth.validateAuthToken(authToken); err != nil {
			return err
		}

		err := auth.db.DeleteUser(ctx, userID)

		if errors.Is(err, errors.ErrNotFound) {
			userIDStr := userID.String()
			log.Warnf("unexisted user: %s", userIDStr)
			tracing.AddEventToSpan(ctx, "unexisted user", map[string]interface{}{"user_id": userIDStr})
			err = nil
		}

		return err
	})
}

func (auth Authenticator) UserIDByToken(ctx context.Context, token string) (id types.UserID, err error) {
	err = tracing.SpanWrap(ctx, "authenticator.UserIDByToken", func(ctx context.Context) error {
		return errors.ErrNotImplemented
	})
	return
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
		CreateToken(ctx context.Context, login, password string) (token string, err error)
		DeleteToken(ctx context.Context, token string) error
		CreateUser(ctx context.Context, login, password string) (id types.UserID, err error)
		DeleteUser(ctx context.Context, userID types.UserID) error
		UsersLoginList(ctx context.Context) (logins []string, err error)
	}
)
