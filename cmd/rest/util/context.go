package util

import (
	"context"

	"github.com/google/uuid"
)

const UserIDContextKey string = "user_id"

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(UserIDContextKey).(uuid.UUID)
	return userID, ok
}
