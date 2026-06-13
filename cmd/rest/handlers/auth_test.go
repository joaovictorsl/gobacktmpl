package handlers_test

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/handlers"
	"github.com/joaovictorsl/gobacktmpl/internal"
	"github.com/joaovictorsl/gobacktmpl/internal/auth"
	"github.com/joaovictorsl/gobacktmpl/internal/errs"
	"github.com/stretchr/testify/assert"
)

func TestHandleOAuth(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := &internal.Application{
			StartOAuth: func(providerKey string) (string, string, error) {
				assert.Equal(t, "google", providerKey)
				return "http://oauth-url", "base64-verifier", nil
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/auth/google", nil)
		req.SetPathValue("provider", "google")
		rr := httptest.NewRecorder()

		handler := handlers.HandleOAuth(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusTemporaryRedirect, rr.Code)
		assert.Equal(t, "http://oauth-url", rr.Header().Get("Location"))

		cookies := rr.Result().Cookies()
		assert.Len(t, cookies, 1)
		assert.Equal(t, "oauth_flow", cookies[0].Name)
		assert.Equal(t, "base64-verifier", cookies[0].Value)
	})

	t.Run("invalid provider", func(t *testing.T) {
		app := &internal.Application{
			StartOAuth: func(providerKey string) (string, string, error) {
				return "", "", errs.ErrOAuthInvalidProvider
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/auth/invalid", nil)
		req.SetPathValue("provider", "invalid")
		rr := httptest.NewRecorder()

		handler := handlers.HandleOAuth(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestHandleOAuthCallback(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := &internal.Application{
			OAuthCallback: func(ctx context.Context, providerKey, code, state, b64StateVerifier string) (auth.TokensInfo, error) {
				assert.Equal(t, "google", providerKey)
				assert.Equal(t, "code123", code)
				assert.Equal(t, "state123", state)
				assert.Equal(t, "raw-verifier", b64StateVerifier)
				return auth.TokensInfo{
					ATok:          "access-token",
					ATokExpiresAt: time.Now().Add(time.Hour),
					RTok:          "refresh-token",
					RTokExpiresAt: time.Now().Add(time.Hour * 24),
				}, nil
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/auth/google/callback?code=code123&state=state123", nil)
		req.SetPathValue("provider", "google")

		b64Verifier := base64.StdEncoding.EncodeToString([]byte("raw-verifier"))
		req.AddCookie(&http.Cookie{Name: "oauth_flow", Value: b64Verifier})

		rr := httptest.NewRecorder()

		handler := handlers.HandleOAuthCallback(app, "/home")
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusFound, rr.Code)
		assert.Equal(t, "/home", rr.Header().Get("Location"))

		cookies := rr.Result().Cookies()
		assert.Len(t, cookies, 3)
	})

	t.Run("missing cookie", func(t *testing.T) {
		app := &internal.Application{}
		req := httptest.NewRequest(http.MethodGet, "/auth/google/callback", nil)
		rr := httptest.NewRecorder()

		handler := handlers.HandleOAuthCallback(app, "/home")
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Contains(t, rr.Body.String(), "state cookie missing")
	})
}

func TestHandleRefresh(t *testing.T) {
	validUUID := uuid.New()

	t.Run("success", func(t *testing.T) {
		app := &internal.Application{
			AuthRefresh: func(ctx context.Context, rTokID uuid.UUID) (auth.TokensInfo, error) {
				assert.Equal(t, validUUID, rTokID)
				return auth.TokensInfo{
					ATok:          "new-access-token",
					ATokExpiresAt: time.Now().Add(time.Hour),
					RTok:          "new-refresh-token",
					RTokExpiresAt: time.Now().Add(time.Hour * 24),
				}, nil
			},
		}

		req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "rtok", Value: validUUID.String()})
		rr := httptest.NewRecorder()

		handler := handlers.HandleRefresh(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		cookies := rr.Result().Cookies()
		assert.Len(t, cookies, 2)
	})

	t.Run("missing token", func(t *testing.T) {
		app := &internal.Application{}
		req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
		rr := httptest.NewRecorder()

		handler := handlers.HandleRefresh(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("invalid token format", func(t *testing.T) {
		app := &internal.Application{}
		req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "rtok", Value: "not-a-uuid"})
		rr := httptest.NewRecorder()

		handler := handlers.HandleRefresh(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("expired token", func(t *testing.T) {
		app := &internal.Application{
			AuthRefresh: func(ctx context.Context, rTokID uuid.UUID) (auth.TokensInfo, error) {
				return auth.TokensInfo{}, errs.ErrTokenExpired
			},
		}

		req := httptest.NewRequest(http.MethodPost, "/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "rtok", Value: validUUID.String()})
		rr := httptest.NewRecorder()

		handler := handlers.HandleRefresh(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})
}

func TestHandleSignOut(t *testing.T) {
	validUUID := uuid.New()

	t.Run("success", func(t *testing.T) {
		app := &internal.Application{
			AuthSignOut: func(ctx context.Context, rTokID uuid.UUID) error {
				assert.Equal(t, validUUID, rTokID)
				return nil
			},
		}

		req := httptest.NewRequest(http.MethodPost, "/signout", nil)
		req.AddCookie(&http.Cookie{Name: "rtok", Value: validUUID.String()})
		rr := httptest.NewRecorder()

		handler := handlers.HandleSignOut(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		cookies := rr.Result().Cookies()
		assert.Len(t, cookies, 2)
		for _, c := range cookies {
			assert.Equal(t, "", c.Value)
			assert.Equal(t, -1, c.MaxAge)
		}
	})

	t.Run("failure on store", func(t *testing.T) {
		app := &internal.Application{
			AuthSignOut: func(ctx context.Context, rTokID uuid.UUID) error {
				return errors.New("db error")
			},
		}

		req := httptest.NewRequest(http.MethodPost, "/signout", nil)
		req.AddCookie(&http.Cookie{Name: "rtok", Value: validUUID.String()})
		rr := httptest.NewRecorder()

		handler := handlers.HandleSignOut(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})
}
