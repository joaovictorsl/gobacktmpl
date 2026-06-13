package internal

import (
	"context"
	"log/slog"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/config"
	"github.com/joaovictorsl/gobacktmpl/internal/auth"
	"github.com/joaovictorsl/gobacktmpl/internal/auth/jwt"
	"github.com/joaovictorsl/gobacktmpl/internal/data"
)

type Application struct {
	StartOAuth           func(providerKey string) (pUrl, b64StateVerifier string, err error)
	OAuthCallback        func(ctx context.Context, providerKey, code, state, b64StateVerifier string) (auth.TokensInfo, error)
	AuthRefresh          func(ctx context.Context, rTokID uuid.UUID) (auth.TokensInfo, error)
	AuthSignOut          func(ctx context.Context, rTokID uuid.UUID) error
	ValidateTokenSubject func(tokenString string) (uuid.UUID, error)
	GetUserByID          func(ctx context.Context, id uuid.UUID) (data.User, error)
}

func NewApplication(cfg *config.Config, pool *pgxpool.Pool, oauthProviders map[string]auth.OAuthProvider) *Application {
	slog.SetDefault(
		slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.Level(cfg.LogLevel),
			}),
		),
	)

	userStore := data.NewUserStore(pool)
	refreshTokenStore := data.NewRefreshTokenStore(pool)

	jwtManager, err := jwt.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		panic(err)
	}
	return &Application{
		auth.GetStartOAuth(oauthProviders),
		auth.GetOAuthCallback(oauthProviders, cfg.RefreshTokenTTL, userStore, refreshTokenStore, jwtManager),
		auth.GetAuthRefresh(cfg.RefreshTokenTTL, refreshTokenStore, jwtManager),
		auth.GetAuthSignOut(refreshTokenStore),
		jwtManager.ValidateSubject,
		userStore.GetByID,
	}
}
