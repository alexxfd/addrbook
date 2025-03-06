package auth

import (
	"context"

	"gateway/src/types"
)

// TODO addrbook: ? перенести в другую папку ?

func WithToken(ctx context.Context, token types.Token) context.Context {
	return context.WithValue(ctx, tokenKey, token)
}

func FromContext(ctx context.Context) (token types.Token, got bool) {
	token, got = ctx.Value(tokenKey).(types.Token)
	return
}

type (
	keyType int
)

const (
	tokenKey keyType = 123
)
