package data

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenStore struct {
	db *pgxpool.Pool
}

func NewRefreshTokenStore(db *pgxpool.Pool) *RefreshTokenStore {
	return &RefreshTokenStore{db: db}
}

func (store *RefreshTokenStore) Insert(ctx context.Context, userID uuid.UUID, rTok uuid.UUID, expiresAt time.Time) error {
	q := New(store.db)
	return mapErr(q.CreateRefreshToken(ctx, CreateRefreshTokenParams{
		UserID:    userID,
		Value:     rTok,
		ExpiresAt: expiresAt,
	}))
}

func (store *RefreshTokenStore) Get(ctx context.Context, rTok uuid.UUID) (RefreshToken, error) {
	q := New(store.db)
	tok, err := q.GetRefreshTokenByValue(ctx, rTok)
	return tok, mapErr(err)
}

func (store *RefreshTokenStore) Update(ctx context.Context, oldRTok uuid.UUID, newRTok uuid.UUID, newRTokExpiresAt time.Time) error {
	q := New(store.db)
	return mapErr(q.UpdateRefreshToken(ctx, UpdateRefreshTokenParams{
		NewValue:  newRTok,
		OldValue:  oldRTok,
		ExpiresAt: newRTokExpiresAt,
	}))
}

func (store *RefreshTokenStore) Delete(ctx context.Context, rTok uuid.UUID) error {
	q := New(store.db)
	return mapErr(q.DeleteRefreshToken(ctx, rTok))
}
