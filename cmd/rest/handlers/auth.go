package handlers

import (
	"encoding/base64"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/joaovictorsl/gobacktmpl/internal"
	"github.com/joaovictorsl/gobacktmpl/internal/errs"
)

func HandleOAuth(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		providerKey := r.PathValue("provider")

		pUrl, b64StateVerifier, err := app.StartOAuth(providerKey)
		if err != nil {
			switch err {
			case errs.ErrOAuthInvalidProvider:
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			default:
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
		}

		http.SetCookie(
			w,
			&http.Cookie{
				Name:     "oauth_flow",
				Value:    b64StateVerifier,
				Path:     "/",
				MaxAge:   int((5 * time.Minute).Seconds()),
				Secure:   false,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			},
		)

		http.Redirect(w, r, pUrl, http.StatusTemporaryRedirect)
	}
}

func HandleOAuthCallback(app *internal.Application, postLoginRedirect string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		providerKey := r.PathValue("provider")
		query := r.URL.Query()
		code := query.Get("code")
		state := query.Get("state")
		cookie, err := r.Cookie("oauth_flow")
		if err != nil {
			http.Error(w, "state cookie missing", http.StatusBadRequest)
			return
		}

		b64StateVerifier, err := base64.StdEncoding.DecodeString(cookie.Value)
		if err != nil {
			http.Error(w, "tampered cookie", http.StatusBadRequest)
			return
		}

		tokensInfo, err := app.OAuthCallback(r.Context(), providerKey, code, state, string(b64StateVerifier))

		http.SetCookie(w, configCookie("rtok", tokensInfo.RTok, tokensInfo.RTokExpiresAt, true))
		http.SetCookie(w, configCookie("atok", tokensInfo.ATok, tokensInfo.ATokExpiresAt, true))
		http.SetCookie(w, &http.Cookie{
			Name:   "oauth_flow",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})

		http.Redirect(w, r, postLoginRedirect, http.StatusFound)
	}
}

func HandleRefresh(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rTokCookie, err := r.Cookie("rtok")
		if err != nil {
			http.Error(w, "missing refresh token", http.StatusBadRequest)
			return
		}

		rTokValue, err := uuid.Parse(rTokCookie.Value)
		if err != nil {
			http.Error(w, "invalid refresh token", http.StatusBadRequest)
			return
		}

		tokensInfo, err := app.AuthRefresh(r.Context(), rTokValue)
		if err != nil {
			switch err {
			case errs.ErrNotFound:
				http.Error(w, "invalid refresh token", http.StatusBadRequest)
				return
			case errs.ErrTokenExpired:
				http.Error(w, "expired refresh token", http.StatusUnauthorized)
				return
			default:
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
		}

		http.SetCookie(w, configCookie("rtok", tokensInfo.RTok, tokensInfo.RTokExpiresAt, true))
		http.SetCookie(w, configCookie("atok", tokensInfo.ATok, tokensInfo.ATokExpiresAt, true))

		w.WriteHeader(http.StatusOK)
	}
}

func HandleSignOut(app *internal.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rTokCookie, err := r.Cookie("rtok")
		if err == nil {
			rTokValue, err := uuid.Parse(rTokCookie.Value)
			if err == nil {
				if err := app.AuthSignOut(r.Context(), rTokValue); err != nil {
					http.Error(w, "internal server error", http.StatusInternalServerError)
					return
				}
			}
		}

		http.SetCookie(w, &http.Cookie{
			Name:   "rtok",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})

		http.SetCookie(w, &http.Cookie{
			Name:   "atok",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})

		w.WriteHeader(http.StatusOK)
	}
}

func configCookie(
	name string,
	value string,
	expiresAt time.Time,
	httpOnly bool,
) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Expires:  expiresAt,
		Secure:   false,
		HttpOnly: httpOnly,
		SameSite: http.SameSiteLaxMode,
	}
}
