package api

import (
	"context"
	"net/url"
)

// ListContentGroups returns GET /domains/{domainID}/content-groups (one page, raw JSON).
func (c *Client) ListContentGroups(ctx context.Context, domainID string) ([]byte, error) {
	path := "/domains/" + url.PathEscape(domainID) + "/content-groups"
	raw, status, err := c.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllContentGroups follows pagination for content groups.
func (c *Client) ListAllContentGroups(ctx context.Context, domainID string) ([]map[string]any, error) {
	var all []map[string]any
	tok := ""
	for {
		q := url.Values{}
		if tok != "" {
			q.Set("page_token", tok)
		}
		q.Set("page_size", "100")
		path := "/domains/" + url.PathEscape(domainID) + "/content-groups"
		raw, status, err := c.Get(ctx, path, q)
		if err != nil {
			return nil, err
		}
		if status >= 400 {
			return nil, &StatusError{StatusCode: status, Body: string(raw)}
		}
		items, next, err := PageItems(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}
