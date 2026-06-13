package auth_test

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joaovictorsl/gobacktmpl/internal/auth"
	"github.com/joaovictorsl/gobacktmpl/internal/auth/providers"
	"github.com/joaovictorsl/gobacktmpl/internal/data"
	"github.com/joaovictorsl/gobacktmpl/internal/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/oauth2"
)

func TestGetStartOAuth(t *testing.T) {
	mockProvider := NewMockOAuthProvider(t)
	mockProvider.EXPECT().AuthCodeURL(mock.Anything, mock.Anything, mock.Anything).Return("http://auth-url").Maybe()

	oauthProviders := map[string]auth.OAuthProvider{
		"google": mockProvider,
	}

	startOAuth := auth.GetStartOAuth(oauthProviders)

	t.Run("valid Provider", func(t *testing.T) {
		pUrl, b64StateVerifier, err := startOAuth("google")
		assert.NoError(t, err)
		assert.Equal(t, "http://auth-url", pUrl)
		assert.NotEmpty(t, b64StateVerifier)

		decoded, err := base64.StdEncoding.DecodeString(b64StateVerifier)
		assert.NoError(t, err)
		parts := strings.Split(string(decoded), ":")
		assert.Len(t, parts, 2)
	})

	t.Run("invalid Provider", func(t *testing.T) {
		_, _, err := startOAuth("invalid")
		assert.ErrorIs(t, err, errs.ErrOAuthInvalidProvider)
	})
}

func TestGetAuthSignOut(t *testing.T) {
	mockRefreshStore := NewMockRefreshTokenStore(t)
	rTokID := uuid.New()

	mockRefreshStore.EXPECT().Delete(mock.Anything, rTokID).Return(nil).Once()
	mockRefreshStore.EXPECT().Delete(mock.Anything, mock.Anything).Return(errs.ErrFailedStoreOperation).Once()

	signOut := auth.GetAuthSignOut(mockRefreshStore)

	t.Run("success", func(t *testing.T) {
		err := signOut(context.Background(), rTokID)
		assert.NoError(t, err)
	})

	t.Run("store failure", func(t *testing.T) {
		err := signOut(context.Background(), uuid.New())
		assert.ErrorIs(t, err, errs.ErrFailedStoreOperation)
	})
}

func TestGetAuthRefresh(t *testing.T) {
	rTokTtl := time.Hour
	jwtGen := NewMockJwtGenerator(t)
	refreshStore := NewMockRefreshTokenStore(t)

	refresh := auth.GetAuthRefresh(rTokTtl, refreshStore, jwtGen)

	validRTokID := uuid.New()
	expiredRTokID := uuid.New()
	userID := uuid.New()

	validRTok := data.RefreshToken{
		UserID:    userID,
		ExpiresAt: time.Now().Add(time.Hour),
	}

	expiredRTok := data.RefreshToken{
		UserID:    userID,
		ExpiresAt: time.Now().Add(-time.Hour),
	}

	refreshStore.EXPECT().Get(mock.Anything, validRTokID).Return(validRTok, nil).Maybe()
	refreshStore.EXPECT().Get(mock.Anything, expiredRTokID).Return(expiredRTok, nil).Maybe()
	refreshStore.EXPECT().Get(mock.Anything, mock.Anything).Return(data.RefreshToken{}, errs.ErrNotFound).Maybe()

	refreshStore.EXPECT().Delete(mock.Anything, expiredRTokID).Return(nil).Maybe()
	refreshStore.EXPECT().Update(mock.Anything, validRTokID, mock.Anything, mock.Anything).Return(nil).Maybe()

	jwtGen.EXPECT().Generate(userID).Return("new-jwt", time.Now().Add(time.Minute*15), nil).Maybe()

	t.Run("success", func(t *testing.T) {
		info, err := refresh(context.Background(), validRTokID)
		assert.NoError(t, err)
		assert.Equal(t, "new-jwt", info.ATok)
		assert.NotEmpty(t, info.RTok)
	})

	t.Run("token Expired", func(t *testing.T) {
		_, err := refresh(context.Background(), expiredRTokID)
		assert.ErrorIs(t, err, errs.ErrTokenExpired)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := refresh(context.Background(), uuid.New())
		assert.ErrorIs(t, err, errs.ErrNotFound)
	})
}

func TestGetOAuthCallback(t *testing.T) {
	mockProvider := NewMockOAuthProvider(t)
	userStore := NewMockUserStore(t)
	refreshStore := NewMockRefreshTokenStore(t)
	jwtGen := NewMockJwtGenerator(t)

	oauthProviders := map[string]auth.OAuthProvider{
		"google": mockProvider,
	}

	callback := auth.GetOAuthCallback(oauthProviders, time.Hour, userStore, refreshStore, jwtGen)

	state := "valid-state"
	verifier := "valid-verifier"
	b64StateVerifier := base64.StdEncoding.EncodeToString([]byte(state + ":" + verifier))
	code := "valid-code"
	ctx := context.Background()

	t.Run("invalid provider", func(t *testing.T) {
		_, err := callback(ctx, "invalid", code, state, b64StateVerifier)
		assert.ErrorIs(t, err, errs.ErrOAuthInvalidProvider)
	})

	t.Run("invalid state verifier - not base64", func(t *testing.T) {
		_, err := callback(ctx, "google", code, state, "invalid-base-64!")
		assert.ErrorIs(t, err, errs.ErrOAuthInvalidStateVerifier)
	})

	t.Run("invalid state verifier - missing colon", func(t *testing.T) {
		b64 := base64.StdEncoding.EncodeToString([]byte("invalidstateverifier"))
		_, err := callback(ctx, "google", code, state, b64)
		assert.ErrorIs(t, err, errs.ErrOAuthInvalidStateVerifier)
	})

	t.Run("state mismatch", func(t *testing.T) {
		_, err := callback(ctx, "google", code, "different-state", b64StateVerifier)
		assert.ErrorIs(t, err, errs.ErrOAuthStateMismatch)
	})

	t.Run("success - existing user", func(t *testing.T) {
		tok := &oauth2.Token{}
		pu := &providers.ProviderUser{ID: "provider-id-1", Email: "test@test.com"}
		u := data.User{ID: uuid.New()}

		mockProvider.EXPECT().Exchange(ctx, code, mock.Anything).Return(tok, nil).Once()
		mockProvider.EXPECT().GetUser(ctx, tok).Return(pu, nil).Once()
		userStore.EXPECT().GetUserByProvider(ctx, "google", pu.ID).Return(u, nil).Once()

		jwtGen.EXPECT().Generate(u.ID).Return("aTok", time.Now(), nil).Once()
		refreshStore.EXPECT().Insert(ctx, u.ID, mock.Anything, mock.Anything).Return(nil).Once()

		info, err := callback(ctx, "google", code, state, b64StateVerifier)
		assert.NoError(t, err)
		assert.Equal(t, "aTok", info.ATok)
	})

	t.Run("success - new user", func(t *testing.T) {
		tok := &oauth2.Token{}
		pu := &providers.ProviderUser{ID: "provider-id-2", Email: "new@test.com"}
		uID := uuid.New()

		mockProvider.EXPECT().Exchange(ctx, code, mock.Anything).Return(tok, nil).Once()
		mockProvider.EXPECT().GetUser(ctx, tok).Return(pu, nil).Once()
		userStore.EXPECT().GetUserByProvider(ctx, "google", pu.ID).Return(data.User{}, errs.ErrNotFound).Once()
		userStore.EXPECT().CreateUserAndLinkAccount(ctx, pu.Email, "google", pu.ID).Return(uID, nil).Once()

		jwtGen.EXPECT().Generate(uID).Return("aTok", time.Now(), nil).Once()
		refreshStore.EXPECT().Insert(ctx, uID, mock.Anything, mock.Anything).Return(nil).Once()

		info, err := callback(ctx, "google", code, state, b64StateVerifier)
		assert.NoError(t, err)
		assert.Equal(t, "aTok", info.ATok)
	})
}
