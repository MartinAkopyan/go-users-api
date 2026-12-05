package http

import (
	"context"

	"github.com/MartinAkopyan/go-users-api/internal/domain"
)

type contextKey string

const userKey contextKey = "user"

type authUser struct {
	ID   int64
	Role domain.Role
}

func userFromContext(ctx context.Context) (authUser, bool) {
	u, ok := ctx.Value(userKey).(authUser)

	return u, ok
}
