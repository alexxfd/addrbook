package logic

import (
	"context"

	"authenticator/src/types"

	"tools/errors"
	"tools/observability/tracing"
)

func NewAuthenticator(db DatabaseAdapter, mq MsgQueueProducer) *Authenticator {
	return &Authenticator{db: db, mq: mq}
}

// TODO addrbook: запилить хэширование пароля (? использовать для пароля отдельный тип ?)
// TODO addrbook: заиспользовать AddEventToSpan в составных операциях (если они будут)
// TODO addrbook: реализовать методы
// TODO addrbook: добавить отказоустойчивую (!!!) отправку сообщений в кафку: в events_log - все события, в addrbook - удаление пользака (? отдельной "темой" ?)
// TODO addrbook: добавить "разгребатор" очереди на отправку в кафку
func (auth Authenticator) Login(ctx context.Context, login, password string) (token string, err error) {
	err = tracing.SpanWrap(ctx, "authenticator.Login", func(ctx context.Context) error {
		return errors.ErrNotImplemented
	})
	return
}

func (auth Authenticator) Logout(ctx context.Context, token string) error {
	return tracing.SpanWrap(ctx, "authenticator.Logout", func(ctx context.Context) error {
		return errors.ErrNotImplemented
	})
}

func (auth Authenticator) UserCreate(ctx context.Context, authToken, login, password string) (id types.UserID, err error) {
	err = tracing.SpanWrap(ctx, "authenticator.UserCreate", func(ctx context.Context) error {
		return errors.ErrNotImplemented
	})
	return
}

func (auth Authenticator) UsersLoginList(ctx context.Context, authToken string) (logins []string, err error) {
	err = tracing.SpanWrap(ctx, "authenticator.UserLoginList", func(ctx context.Context) error {
		return errors.ErrNotImplemented
	})
	return
}

func (auth Authenticator) UserDelete(ctx context.Context, authToken string, userID types.UserID) error {
	return tracing.SpanWrap(ctx, "authenticator.UserDelete", func(ctx context.Context) error {
		return errors.ErrNotImplemented
	})
}

func (auth Authenticator) UserIDByToken(ctx context.Context, token string) (id types.UserID, err error) {
	err = tracing.SpanWrap(ctx, "authenticator.UserIDByToken", func(ctx context.Context) error {
		return errors.ErrNotImplemented
	})
	return
}

type (
	Authenticator struct {
		db DatabaseAdapter
		mq MsgQueueProducer
	}

	DatabaseAdapter interface{}

	MsgQueueProducer interface{}
)
