package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// IDPMetadata is returned by GET /api/access/v1alpha1/idp/discover.
type IDPMetadata struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
}

// Discover loads OAuth endpoints for the org from the Access API.
func Discover(ctx context.Context, baseURL, orgID string, hc *http.Client) (*IDPMetadata, error) {
	if hc == nil {
		hc = http.DefaultClient
	}
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("api url: %w", err)
	}
	ref, err := u.Parse("/api/access/v1alpha1/idp/discover")
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ref.String(), nil)
	if err != nil {
		return nil, err
	}
	if orgID != "" {
		req.Header.Set("x-pryon-org-id", orgID)
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("idp discover: %s: %s", res.Status, strings.TrimSpace(string(body)))
	}
	var meta IDPMetadata
	if err := json.Unmarshal(body, &meta); err != nil {
		return nil, fmt.Errorf("idp discover json: %w", err)
	}
	if meta.AuthorizationEndpoint == "" || meta.TokenEndpoint == "" {
		return nil, fmt.Errorf("idp discover: missing authorization_endpoint or token_endpoint")
	}
	return &meta, nil
}
