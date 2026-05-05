package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/auth"
)

// KnowledgeRESTPrefix is the path prefix for the Knowledge REST API.
const KnowledgeRESTPrefix = "/api/knowledge/v1alpha1"

// AccessRESTPrefix is the path prefix for the Access REST API.
const AccessRESTPrefix = "/api/access/v1alpha1"

// ConnectorRESTPrefix is the path prefix for the Connector REST API (UCP).
const ConnectorRESTPrefix = "/api/connector/v1alpha1"

// InsightsRESTPrefix is the path prefix for the external Insights REST API.
const InsightsRESTPrefix = "/api/insights/v1alpha1"

// Client calls the Knowledge REST API with bearer auth and x-pryon-org-id when org_id is set.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// NewClient validates config and returns a client that injects the bearer token on each request.
func NewClient(ctx context.Context) (*Client, error) {
	base := auth.APIBaseURL()
	if base == "" {
		return nil, fmt.Errorf("api base URL is required (set --api-url or api.url in config)")
	}
	if _, _, err := auth.ResolveAccessToken(ctx); err != nil {
		return nil, err
	}
	hc := &http.Client{
		Timeout: 120 * time.Second,
		Transport: &authTransport{
			base: http.DefaultTransport,
		},
	}
	return &Client{
		BaseURL: strings.TrimRight(base, "/"),
		HTTP:    hc,
	}, nil
}

type authTransport struct {
	base http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tok, _, err := auth.ResolveAccessToken(req.Context())
	if err != nil {
		return nil, err
	}
	r2 := req.Clone(req.Context())
	r2.Header.Set("Authorization", "Bearer "+tok)
	return t.base.RoundTrip(r2)
}

// Get performs GET path (relative to KnowledgeRESTPrefix) with optional query string.
func (c *Client) Get(ctx context.Context, path string, q url.Values) ([]byte, int, error) {
	return c.do(ctx, http.MethodGet, KnowledgeRESTPrefix, path, nil, q)
}

// PostJSON sends a JSON body to a Knowledge API path.
func (c *Client) PostJSON(ctx context.Context, path string, body []byte) ([]byte, int, error) {
	return c.do(ctx, http.MethodPost, KnowledgeRESTPrefix, path, body, nil)
}

// PostURLEncoded POSTs application/x-www-form-urlencoded to a Knowledge path with no query string.
// Some gateways use this to emulate a GET list when the server expects a non-empty body (grpc-gateway long-query POST→GET).
func (c *Client) PostURLEncoded(ctx context.Context, path string, form url.Values) ([]byte, int, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, err := url.Parse(c.BaseURL + KnowledgeRESTPrefix + path)
	if err != nil {
		return nil, 0, err
	}
	body := []byte(form.Encode())
	var lastStatus int
	var lastBody []byte
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 200 * time.Millisecond)
		}
		rdr := bytes.NewReader(body)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), rdr)
		if err != nil {
			return nil, 0, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if org := auth.OrgID(); org != "" {
			req.Header.Set("x-pryon-org-id", org)
		}
		res, err := c.HTTP.Do(req)
		if err != nil {
			return nil, 0, err
		}
		respBody, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
		res.Body.Close()
		if err != nil {
			return nil, res.StatusCode, err
		}
		lastStatus = res.StatusCode
		lastBody = respBody
		if res.StatusCode != http.StatusBadGateway && res.StatusCode != http.StatusServiceUnavailable && res.StatusCode != http.StatusGatewayTimeout {
			return respBody, res.StatusCode, nil
		}
	}
	return lastBody, lastStatus, nil
}

// PatchJSON sends a JSON body to a Knowledge API path.
func (c *Client) PatchJSON(ctx context.Context, path string, body []byte) ([]byte, int, error) {
	return c.do(ctx, http.MethodPatch, KnowledgeRESTPrefix, path, body, nil)
}

// Delete performs DELETE on a Knowledge API path.
func (c *Client) Delete(ctx context.Context, path string) ([]byte, int, error) {
	return c.do(ctx, http.MethodDelete, KnowledgeRESTPrefix, path, nil, nil)
}

// GetAccess performs GET on the Access API (adds x-pryon-org-id when org is configured).
func (c *Client) GetAccess(ctx context.Context, path string, q url.Values) ([]byte, int, error) {
	return c.do(ctx, http.MethodGet, AccessRESTPrefix, path, nil, q)
}

// PostAccessJSON sends a JSON body to an Access API path.
func (c *Client) PostAccessJSON(ctx context.Context, path string, body []byte) ([]byte, int, error) {
	return c.do(ctx, http.MethodPost, AccessRESTPrefix, path, body, nil)
}

// PatchAccessJSON sends a JSON body to an Access API path.
func (c *Client) PatchAccessJSON(ctx context.Context, path string, body []byte) ([]byte, int, error) {
	return c.do(ctx, http.MethodPatch, AccessRESTPrefix, path, body, nil)
}

// DeleteAccess sends DELETE on an Access API path.
func (c *Client) DeleteAccess(ctx context.Context, path string) ([]byte, int, error) {
	return c.do(ctx, http.MethodDelete, AccessRESTPrefix, path, nil, nil)
}

// PostConnectorJSON sends JSON to a Connector API path (adds x-pryon-org-id when org is configured).
func (c *Client) PostConnectorJSON(ctx context.Context, path string, body []byte) ([]byte, int, error) {
	return c.do(ctx, http.MethodPost, ConnectorRESTPrefix, path, body, nil)
}

// GetInsights performs GET on an Insights API path.
func (c *Client) GetInsights(ctx context.Context, path string, q url.Values) ([]byte, int, error) {
	return c.do(ctx, http.MethodGet, InsightsRESTPrefix, path, nil, q)
}

// PostInsightsJSON sends JSON to an Insights API path.
func (c *Client) PostInsightsJSON(ctx context.Context, path string, body []byte) ([]byte, int, error) {
	return c.do(ctx, http.MethodPost, InsightsRESTPrefix, path, body, nil)
}

// PatchInsightsJSON sends JSON to an Insights API path.
func (c *Client) PatchInsightsJSON(ctx context.Context, path string, body []byte) ([]byte, int, error) {
	return c.do(ctx, http.MethodPatch, InsightsRESTPrefix, path, body, nil)
}

// DeleteInsights sends DELETE on an Insights API path.
func (c *Client) DeleteInsights(ctx context.Context, path string) ([]byte, int, error) {
	return c.do(ctx, http.MethodDelete, InsightsRESTPrefix, path, nil, nil)
}

func (c *Client) do(ctx context.Context, method, prefix, path string, body []byte, q url.Values) ([]byte, int, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, err := url.Parse(c.BaseURL + prefix + path)
	if err != nil {
		return nil, 0, err
	}
	if q != nil && len(q) > 0 {
		u.RawQuery = q.Encode()
	}

	var lastStatus int
	var lastBody []byte
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 200 * time.Millisecond)
		}
		var rdr io.Reader
		if len(body) > 0 {
			rdr = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, u.String(), rdr)
		if err != nil {
			return nil, 0, err
		}
		if len(body) > 0 {
			req.Header.Set("Content-Type", "application/json")
		}
		// Multi-tenant APIs expect x-pryon-org-id when the org is not implied by the token alone.
		if org := auth.OrgID(); org != "" {
			if strings.HasPrefix(prefix, KnowledgeRESTPrefix) ||
				strings.HasPrefix(prefix, AccessRESTPrefix) ||
				strings.HasPrefix(prefix, ConnectorRESTPrefix) ||
				strings.HasPrefix(prefix, InsightsRESTPrefix) {
				req.Header.Set("x-pryon-org-id", org)
			}
		}
		res, err := c.HTTP.Do(req)
		if err != nil {
			return nil, 0, err
		}
		respBody, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
		res.Body.Close()
		if err != nil {
			return nil, res.StatusCode, err
		}
		lastStatus = res.StatusCode
		lastBody = respBody
		if res.StatusCode != http.StatusBadGateway && res.StatusCode != http.StatusServiceUnavailable && res.StatusCode != http.StatusGatewayTimeout {
			return respBody, res.StatusCode, nil
		}
	}
	return lastBody, lastStatus, nil
}
