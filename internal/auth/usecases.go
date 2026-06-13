package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/joaovictorsl/gobacktmpl/internal/auth/providers"
	"github.com/joaovictorsl/gobacktmpl/internal/data"
	"github.com/joaovictorsl/gobacktmpl/internal/errs"
	"golang.org/x/oauth2"
)

type (
	UserStore interface {
		GetUserByProvider(ctx context.Context, providerName, providerID string) (data.User, error)
		CreateUserAndLinkAccount(ctx context.Context, email, providerName, providerID string) (uuid.UUID, error)
	}
	OAuthProvider interface {
		AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string
		Exchange(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error)
		GetUser(ctx context.Context, tok *oauth2.Token) (*providers.ProviderUser, error)
	}
	JwtGenerator interface {
		Generate(userID uuid.UUID) (string, time.Time, error)
	}
	RefreshTokenStore interface {
		Insert(ctx context.Context, userID uuid.UUID, rTok uuid.UUID, expiresAt time.Time) error
		Get(ctx context.Context, rTok uuid.UUID) (data.RefreshToken, error)
		Update(ctx context.Context, oldRTok uuid.UUID, newRTok uuid.UUID, newRTokExpiresAt time.Time) error
		Delete(ctx context.Context, rTok uuid.UUID) error
	}
)

func GetStartOAuth(providers map[string]OAuthProvider) func(providerKey string) (pUrl, b64StateVerifier string, err error) {
	return func(providerKey string) (string, string, error) {
		p, ok := providers[providerKey]
		if !ok {
			return "", "", errs.ErrOAuthInvalidProvider
		}

		state := oauth2.GenerateVerifier()
		verifier := oauth2.GenerateVerifier()
		b64StateVerifier := base64.StdEncoding.EncodeToString([]byte(state + ":" + verifier))

		pUrl := p.AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.S256ChallengeOption(verifier))
		return pUrl, b64StateVerifier, nil
	}
}

type TokensInfo struct {
	ATok          string
	ATokExpiresAt time.Time
	RTok          string
	RTokExpiresAt time.Time
}

func GetOAuthCallback(
	providers map[string]OAuthProvider,
	rTokTtl time.Duration,
	userStore UserStore,
	refreshTokenStore RefreshTokenStore,
	jwtGenerator JwtGenerator,
) func(ctx context.Context, providerKey, code, state, b64StateVerifier string) (TokensInfo, error) {
	return func(ctx context.Context, providerKey, code, state, b64StateVerifier string) (TokensInfo, error) {
		p, ok := providers[providerKey]
		if !ok {
			return TokensInfo{}, errs.ErrOAuthInvalidProvider
		}

		raw, err := base64.StdEncoding.DecodeString(b64StateVerifier)
		if err != nil {
			return TokensInfo{}, errs.ErrOAuthInvalidStateVerifier
		}

		data := strings.SplitN(string(raw), ":", 2)
		if len(data) != 2 {
			return TokensInfo{}, errs.ErrOAuthInvalidStateVerifier
		}
		clientState, clientVerifier := data[0], data[1]
		if clientState != state {
			return TokensInfo{}, errs.ErrOAuthStateMismatch
		}

		tok, err := p.Exchange(ctx, code, oauth2.VerifierOption(clientVerifier))
		if err != nil {
			slog.Error(
				"exchanging code",
				"error", err,
				"provider", providerKey,
			)
			return TokensInfo{}, errs.ErrOAuthFailedCodeExchange
		}

		pu, err := p.GetUser(ctx, tok)
		if err != nil {
			slog.Error(
				"getting user from oauth provider",
				"error", err,
				"provider", providerKey,
			)
			return TokensInfo{}, errs.ErrOAuthFailedUserFetch
		}

		u, err := userStore.GetUserByProvider(ctx, providerKey, pu.ID)
		if errors.Is(err, errs.ErrNotFound) {
			userID, err := userStore.CreateUserAndLinkAccount(ctx, pu.Email, providerKey, pu.ID)
			if err != nil {
				slog.Error(
					"inserting user on oauth",
					"error", err,
					"email", pu.Email,
					"provider", providerKey,
					"provider_id", pu.ID,
				)
				return TokensInfo{}, errs.ErrFailedStoreOperation
			}
			u.ID = userID
		} else if err != nil {
			slog.Error(
				"getting user by provider on oauth",
				"error", err,
				"provider", providerKey,
				"provider_user_id", pu.ID,
			)
			return TokensInfo{}, errs.ErrFailedStoreOperation
		}

		return updateTokens(ctx, u.ID, rTokTtl, jwtGenerator, refreshTokenStore, nil)
	}
}

func GetAuthRefresh(
	rTokTtl time.Duration,
	refreshTokenStore RefreshTokenStore,
	jwtGenerator JwtGenerator,
) func(ctx context.Context, rTokID uuid.UUID) (TokensInfo, error) {
	return func(ctx context.Context, rTokID uuid.UUID) (TokensInfo, error) {
		rTok, err := refreshTokenStore.Get(ctx, rTokID)
		if errors.Is(err, errs.ErrNotFound) {
			return TokensInfo{}, errs.ErrNotFound
		} else if err != nil {
			slog.Error(
				"retrieving refresh token on refresh",
				"error", err,
				"rTok", rTokID.String(),
			)
			return TokensInfo{}, errs.ErrFailedStoreOperation
		}

		if time.Now().After(rTok.ExpiresAt) {
			refreshTokenStore.Delete(ctx, rTokID)
			return TokensInfo{}, errs.ErrTokenExpired
		}

		return updateTokens(ctx, rTok.UserID, rTokTtl, jwtGenerator, refreshTokenStore, &rTokID)
	}
}

func GetAuthSignOut(refreshTokenStore RefreshTokenStore) func(ctx context.Context, rTokID uuid.UUID) error {
	return func(ctx context.Context, rTokID uuid.UUID) error {
		if err := refreshTokenStore.Delete(ctx, rTokID); err != nil {
			slog.Error(
				"deleting refresh token on signout",
				"error", err,
				"rTok", rTokID.String(),
			)
			return errs.ErrFailedStoreOperation
		}

		return nil
	}
}

func updateTokens(
	ctx context.Context,
	userID uuid.UUID,
	rTokTtl time.Duration,
	jwtGenerator JwtGenerator,
	refreshTokenStore RefreshTokenStore,
	oldRTok *uuid.UUID,
) (TokensInfo, error) {
	newRTok, _ := uuid.NewV7()
	aTok, aTokExpiresAt, err := jwtGenerator.Generate(userID)
	if err != nil {
		slog.Error("generating jwt", "error", err, "user_id", userID.String())
		return TokensInfo{}, errs.ErrFailedToGenerateToken
	}

	rTokExpiresAt := time.Now().Add(rTokTtl)

	if oldRTok != nil {
		err = refreshTokenStore.Update(ctx, *oldRTok, newRTok, rTokExpiresAt)
	} else {
		err = refreshTokenStore.Insert(ctx, userID, newRTok, rTokExpiresAt)
	}
	if err != nil {
		slog.Error("persisting refresh token", "error", err, "user_id", userID.String())
		return TokensInfo{}, errs.ErrFailedStoreOperation
	}

	return TokensInfo{aTok, aTokExpiresAt, newRTok.String(), rTokExpiresAt}, nil
}
