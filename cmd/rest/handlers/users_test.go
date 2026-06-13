package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/handlers"
	"github.com/joaovictorsl/gobacktmpl/cmd/rest/util"
	"github.com/joaovictorsl/gobacktmpl/internal"
	"github.com/joaovictorsl/gobacktmpl/internal/data"
	"github.com/stretchr/testify/assert"
)

func TestHandleGetMe(t *testing.T) {
	validUserID := uuid.New()

	t.Run("success", func(t *testing.T) {
		expectedUser := data.User{
			ID: validUserID,
		}

		app := &internal.Application{
			GetUserByID: func(ctx context.Context, id uuid.UUID) (data.User, error) {
				assert.Equal(t, validUserID, id)
				return expectedUser, nil
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		ctx := context.WithValue(req.Context(), util.UserIDContextKey, validUserID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()

		handler := handlers.HandleGetMe(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var responseUser data.User
		err := json.NewDecoder(rr.Body).Decode(&responseUser)
		assert.NoError(t, err)
		assert.Equal(t, expectedUser.ID, responseUser.ID)
	})

	t.Run("unauthorized (missing user ID in context)", func(t *testing.T) {
		app := &internal.Application{}

		req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		rr := httptest.NewRecorder()

		handler := handlers.HandleGetMe(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})

	t.Run("internal server error (failed to get user)", func(t *testing.T) {
		app := &internal.Application{
			GetUserByID: func(ctx context.Context, id uuid.UUID) (data.User, error) {
				return data.User{}, errors.New("db error")
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		ctx := context.WithValue(req.Context(), util.UserIDContextKey, validUserID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()

		handler := handlers.HandleGetMe(app)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	})
}
