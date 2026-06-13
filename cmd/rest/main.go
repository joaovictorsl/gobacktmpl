package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/config"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/server"
	"github.com/joaovictorsl/gobacktmpl/internal"
	"github.com/joaovictorsl/gobacktmpl/internal/auth"
	"github.com/joaovictorsl/gobacktmpl/internal/auth/providers"
)

func main() {
	cfg, err := config.New("config.yml")
	if err != nil {
		panic(err)
	}

	poolCtx, poolCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer poolCancel()

	pool, err := pgxpool.New(poolCtx, cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	oauthProviders := map[string]auth.OAuthProvider{
		"google": providers.NewGoogleProvider(
			cfg.GoogleClientID,
			cfg.GoogleClientSecret,
			cfg.GoogleRedirectURL,
		),
	}

	app := internal.NewApplication(cfg, pool, oauthProviders)
	server.New(app, cfg).Run()
}
