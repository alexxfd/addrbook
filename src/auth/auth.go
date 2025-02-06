package auth

import (
	"context"
)

// TODO addrbook: запилить хэширование пароля
// TODO addrbook: ? перенести в другую папку ?

func WithToken(ctx context.Context, token Token) context.Context {
	return context.WithValue(ctx, tokenKey, token)
}

func FromContext(ctx context.Context) (token Token, got bool) {
	token, got = ctx.Value(tokenKey).(Token)
	return
}

type (
	Token string

	keyType int
)

const (
	tokenKey keyType = 123
)
