package api

import (
	"context"
	"net/url"
)

// GetDomain returns GET /domains/{domainID}.
func (c *Client) GetDomain(ctx context.Context, domainID string) (map[string]any, error) {
	raw, status, err := c.Get(ctx, "/domains/"+url.PathEscape(domainID), nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}
