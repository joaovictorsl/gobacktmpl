package providers

import (
	"encoding/json"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func NewGoogleProvider(clientID, clientSecret, redirectURL string) *OAuthProvider {
	return &OAuthProvider{
		Config: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			Endpoint:     google.Endpoint,
			RedirectURL:  redirectURL,
			Scopes:       []string{"email"},
		},
		Name:        "google",
		UserInfoURL: "https://www.googleapis.com/oauth2/v3/userinfo",
		ParseUser: func(raw []byte) (*ProviderUser, error) {
			var g struct {
				Sub   string `json:"sub"`
				Email string `json:"email"`
			}
			if err := json.Unmarshal(raw, &g); err != nil {
				return nil, err
			}
			return &ProviderUser{ID: g.Sub, Email: g.Email}, nil
		},
	}
}
