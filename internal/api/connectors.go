package api

import (
	"context"
	"net/url"
)

// PullConnectorContents calls POST /connectors/{service_id}/contents:pull for remote listing (discovery).
func (c *Client) PullConnectorContents(ctx context.Context, serviceID string, body []byte) ([]byte, error) {
	path := "/connectors/" + url.PathEscape(serviceID) + "/contents:pull"
	raw, status, err := c.PostConnectorJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}
