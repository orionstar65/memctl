package pryonoauth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// ClientCredentialsParams configures the OAuth2 client-credentials grant against a Pryon IdP.
type ClientCredentialsParams struct {
	TokenURL     string
	ClientID     string
	ClientSecret string
	// Audience is the OAuth resource indicator sent as the audience parameter (default https://pryon/api).
	Audience   string
	HTTPClient *http.Client
	Insecure   bool
}

// TokenClientCredentials returns a token using the client-credentials grant with the given audience
// (or https://pryon/api when Audience is empty).
func TokenClientCredentials(ctx context.Context, p ClientCredentialsParams) (*oauth2.Token, error) {
	if p.TokenURL == "" || p.ClientID == "" || p.ClientSecret == "" {
		return nil, fmt.Errorf("pryonoauth: TokenURL, ClientID, and ClientSecret are required")
	}
	aud := effectiveAudience(p.Audience)
	cfg := &clientcredentials.Config{
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		TokenURL:     p.TokenURL,
		EndpointParams: url.Values{
			"audience": {aud},
		},
	}
	tokenCtx := ctx
	var hc *http.Client
	if p.Insecure {
		hc = httpClient(true, 0)
	} else if p.HTTPClient != nil {
		hc = p.HTTPClient
	}
	if hc != nil {
		tokenCtx = context.WithValue(ctx, oauth2.HTTPClient, hc)
	}
	return cfg.Token(tokenCtx)
}
