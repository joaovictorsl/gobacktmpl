package data

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ROLE_USER = "USER"
	ROLE_DEV  = "DEV"
)

type UserStore struct {
	db *pgxpool.Pool
}

func NewUserStore(db *pgxpool.Pool) *UserStore {
	return &UserStore{db: db}
}

func (store *UserStore) GetUserByProvider(ctx context.Context, providerName string, providerID string) (User, error) {
	q := New(store.db)
	u, err := q.GetUserByProvider(ctx, GetUserByProviderParams{
		Provider:       providerName,
		ProviderUserID: providerID,
	})
	return u, mapErr(err)
}

func (store *UserStore) CreateUserAndLinkAccount(ctx context.Context, email, providerName, providerID string) (uuid.UUID, error) {
	tx, err := store.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, mapErr(err)
	}
	defer tx.Rollback(ctx)

	qtx := New(tx)
	userID, err := qtx.CreateUser(ctx, email)
	if err != nil {
		return uuid.Nil, mapErr(err)
	}

	if err := qtx.CreateLinkedAccount(ctx, CreateLinkedAccountParams{
		UserID:         userID,
		Provider:       providerName,
		ProviderUserID: providerID,
	}); err != nil {
		return uuid.Nil, mapErr(err)
	}

	return userID, mapErr(tx.Commit(ctx))
}

func (store *UserStore) GetByID(ctx context.Context, userID uuid.UUID) (User, error) {
	q := New(store.db)
	u, err := q.GetUserByID(ctx, userID)
	return u, mapErr(err)
}
