package api

import (
	"context"
)

// ListOrgServices returns GET /api/access/v1alpha1/services (raw JSON).
func (c *Client) ListOrgServices(ctx context.Context) ([]byte, error) {
	raw, status, err := c.GetAccess(ctx, "/services", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}
