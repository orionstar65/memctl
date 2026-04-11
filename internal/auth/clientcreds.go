package auth

import (
	"context"
	"net/url"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

const pryonAPIAudience = "https://pryon/api"

// LoginClientCredentials obtains a token using the OAuth2 client credentials grant.
func LoginClientCredentials(ctx context.Context, meta *IDPMetadata, clientID, clientSecret string) (*oauth2.Token, error) {
	conf := &clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     meta.TokenEndpoint,
		EndpointParams: url.Values{
			"audience": {pryonAPIAudience},
		},
	}
	return conf.Token(ctx)
}
