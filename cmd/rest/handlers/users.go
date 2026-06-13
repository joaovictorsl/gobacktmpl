package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/joaovictorsl/gobacktmpl/cmd/rest/util"
	"github.com/joaovictorsl/gobacktmpl/internal"
)

func HandleGetMe(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := util.UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		u, err := app.GetUserByID(r.Context(), userID)
		if err != nil {
			slog.Error("getting user on /users/me", "error", err, "user_id", userID.String())
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(u)
	}
}
