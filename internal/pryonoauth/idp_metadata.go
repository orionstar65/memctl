package pryonoauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// AuthorizationServerEndpoints holds OAuth2 endpoints from an OIDC discovery document.
type AuthorizationServerEndpoints struct {
	TokenURL string
	AuthURL  string
}

// FetchAuthorizationServerMetadata performs a GET on discoveryDocURL (typically an OIDC
// well-known openid-configuration URL) and parses token_endpoint and authorization_endpoint.
func FetchAuthorizationServerMetadata(ctx context.Context, httpClient *http.Client, insecure bool, discoveryDocURL string) (AuthorizationServerEndpoints, error) {
	u := strings.TrimSpace(discoveryDocURL)
	if u == "" {
		return AuthorizationServerEndpoints{}, fmt.Errorf("pryonoauth: discovery document URL is required")
	}
	client := coalesceClient(httpClient, insecure, 10*time.Second)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return AuthorizationServerEndpoints{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return AuthorizationServerEndpoints{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return AuthorizationServerEndpoints{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return AuthorizationServerEndpoints{}, fmt.Errorf("fetch idp metadata: %s", resp.Status)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(body, &doc); err != nil {
		return AuthorizationServerEndpoints{}, err
	}
	var out AuthorizationServerEndpoints
	if err := json.Unmarshal(doc["token_endpoint"], &out.TokenURL); err != nil || out.TokenURL == "" {
		return AuthorizationServerEndpoints{}, fmt.Errorf("token_endpoint missing or invalid in discovery document")
	}
	if err := json.Unmarshal(doc["authorization_endpoint"], &out.AuthURL); err != nil || out.AuthURL == "" {
		return AuthorizationServerEndpoints{}, fmt.Errorf("authorization_endpoint missing or invalid in discovery document")
	}
	return out, nil
}
