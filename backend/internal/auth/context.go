package auth

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const (
	KeyUserID   ctxKey = "user_id"
	KeyUserName ctxKey = "username"
	KeyUserRole ctxKey = "role"
)

func WithValue(ctx context.Context, claims Claims) context.Context {
	metaData := map[ctxKey]string{}

	metaData[KeyUserID] = claims.Subject
	metaData[KeyUserName] = claims.Username
	metaData[KeyUserRole] = claims.Role

	for key, value := range metaData {
		ctx = context.WithValue(ctx, key, value)
	}

	return ctx
}

func ClaimsFromContext(ctx context.Context) (Claims, bool) {
	subject, ok := ctx.Value(KeyUserID).(string)
	username, ok := ctx.Value(KeyUserName).(string)
	role, ok := ctx.Value(KeyUserRole).(string)

	claims := Claims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: subject,
		},
	}

	if !ok {
		return Claims{}, false
	}

	return claims, true
}
