package pryonoauth

import (
	"context"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
)

// ResourceOwnerPasswordParams configures the OAuth2 resource-owner password grant.
type ResourceOwnerPasswordParams struct {
	TokenURL   string
	AuthURL    string
	ClientID   string
	Username   string
	Password   string
	HTTPClient *http.Client
	Insecure   bool
}

// TokenResourceOwnerPassword exchanges username and password for tokens (RFC 6749 §4.3).
// AuthURL is optional; the password grant uses TokenURL only.
func TokenResourceOwnerPassword(ctx context.Context, p ResourceOwnerPasswordParams) (*oauth2.Token, error) {
	if p.TokenURL == "" || p.ClientID == "" || p.Username == "" || p.Password == "" {
		return nil, fmt.Errorf("pryonoauth: TokenURL, ClientID, Username, and Password are required")
	}
	cfg := &oauth2.Config{
		ClientID: p.ClientID,
		Endpoint: oauth2.Endpoint{
			TokenURL: p.TokenURL,
			AuthURL:  p.AuthURL,
		},
	}
	reqCtx := ctx
	var hc *http.Client
	if p.Insecure {
		hc = httpClient(true, 0)
	} else if p.HTTPClient != nil {
		hc = p.HTTPClient
	}
	if hc != nil {
		reqCtx = context.WithValue(ctx, oauth2.HTTPClient, hc)
	}
	return cfg.PasswordCredentialsToken(reqCtx, p.Username, p.Password)
}
