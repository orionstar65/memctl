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
	HTTPClient   *http.Client
	Insecure     bool
}

// TokenClientCredentials returns a token using the client-credentials grant with audience
// https://pryon/api (matching auth10cli).
func TokenClientCredentials(ctx context.Context, p ClientCredentialsParams) (*oauth2.Token, error) {
	if p.TokenURL == "" || p.ClientID == "" || p.ClientSecret == "" {
		return nil, fmt.Errorf("pryonoauth: TokenURL, ClientID, and ClientSecret are required")
	}
	cfg := &clientcredentials.Config{
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		TokenURL:     p.TokenURL,
		EndpointParams: url.Values{
			"audience": {AudiencePryonAPI},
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
