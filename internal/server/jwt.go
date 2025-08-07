package server

import (
	"context"
	"github.com/golang-jwt/jwt/v4"
	"log/slog"
	"net/http"
	"os"
	"strings"
)

var jwtSecret = os.Getenv("JWT_SECRET")

type tokenCtxKey struct{}

type claims struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type Token struct {
	ID   uint64
	Name string
	Role string
}

func AuthMiddlewareContext(ctx context.Context, r *http.Request) context.Context {
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))

	cl := claims{}
	parser := new(jwt.Parser)

	jwtToken, err := parser.ParseWithClaims(token, &cl, func(token *jwt.Token) (interface{}, error) { return []byte(jwtSecret), nil })
	if err != nil {
		slog.ErrorContext(ctx, "failed to parse jwt token", "err", err)
		return ctx
	}
	if !jwtToken.Valid {
		slog.ErrorContext(ctx, "jwt token is invalid", "err", err)
		return ctx
	}

	return context.WithValue(ctx, tokenCtxKey{}, Token{
		ID:   cl.ID,
		Name: cl.Name,
		Role: cl.Role,
	})
}

func getTokenFromContext(ctx context.Context) Token {
	val, ok := ctx.Value(tokenCtxKey{}).(Token)
	if !ok {
		return Token{}
	}

	return val
}
