package middleware

import (
	"context"
	"net/http"

	"github.com/joaovictorsl/gobacktmpl/cmd/rest/util"
	"github.com/joaovictorsl/gobacktmpl/internal"
)

func RequiresAuth(app *internal.Application) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("atok")
			if err != nil {
				http.Error(w, "missing access token", http.StatusUnauthorized)
				return
			}

			userID, err := app.ValidateTokenSubject(cookie.Value)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), util.UserIDContextKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
