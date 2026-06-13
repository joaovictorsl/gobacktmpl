package providers

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
)

type ProviderUser struct {
	ID    string
	Email string
}

type UserParser func(raw []byte) (*ProviderUser, error)

type OAuthProvider struct {
	oauth2.Config
	Name        string
	UserInfoURL string
	ParseUser   UserParser
}

func (p *OAuthProvider) GetUser(ctx context.Context, tok *oauth2.Token) (*ProviderUser, error) {
	client := oauth2.NewClient(ctx, oauth2.StaticTokenSource(tok))

	resp, err := client.Get(p.UserInfoURL)
	if err != nil {
		return nil, fmt.Errorf("getting user from %s: %w", p.Name, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading body from %s: %w", p.Name, err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("expected 200 from %s, got %d: %s", p.Name, resp.StatusCode, raw)
	}

	u, err := p.ParseUser(raw)
	if err != nil {
		return nil, fmt.Errorf("parsing %s user: %w", p.Name, err)
	}

	return u, nil
}
