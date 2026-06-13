package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/middleware"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/util"
	"github.com/joaovictorsl/gobacktmpl/internal"
	"github.com/stretchr/testify/assert"
)

func TestRequiresAuth(t *testing.T) {
	t.Run("missing access token cookie", func(t *testing.T) {
		app := &internal.Application{}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rr := httptest.NewRecorder()

		handler := middleware.RequiresAuth(app)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("should not reach next handler")
		}))

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
		assert.Contains(t, rr.Body.String(), "missing access token")
	})

	t.Run("invalid token", func(t *testing.T) {
		app := &internal.Application{
			ValidateTokenSubject: func(tokenString string) (uuid.UUID, error) {
				return uuid.Nil, errors.New("invalid token")
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: "atok", Value: "invalid-token"})
		rr := httptest.NewRecorder()

		handler := middleware.RequiresAuth(app)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("should not reach next handler")
		}))

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
		assert.Contains(t, rr.Body.String(), "unauthorized")
	})

	t.Run("success", func(t *testing.T) {
		expectedUserID := uuid.New()
		app := &internal.Application{
			ValidateTokenSubject: func(tokenString string) (uuid.UUID, error) {
				assert.Equal(t, "valid-token", tokenString)
				return expectedUserID, nil
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: "atok", Value: "valid-token"})
		rr := httptest.NewRecorder()

		nextHandlerCalled := false
		handler := middleware.RequiresAuth(app)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			nextHandlerCalled = true
			userID := r.Context().Value(util.UserIDContextKey)
			assert.Equal(t, expectedUserID, userID)
		}))

		handler.ServeHTTP(rr, req)

		assert.True(t, nextHandlerCalled)
		assert.Equal(t, http.StatusOK, rr.Code)
	})
}
