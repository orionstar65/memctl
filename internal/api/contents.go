package api

import (
	"context"
	"net/url"
)

// ListContents returns GET /contents for a content group (one page, raw JSON).
func (c *Client) ListContents(ctx context.Context, contentGroupID string) ([]byte, error) {
	q := url.Values{}
	q.Set("content_group_id", contentGroupID)
	q.Set("page_size", "100")
	raw, status, err := c.Get(ctx, "/contents", q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllContents follows pagination for contents in a content group.
func (c *Client) ListAllContents(ctx context.Context, contentGroupID string) ([]map[string]any, error) {
	var all []map[string]any
	tok := ""
	for {
		q := url.Values{}
		q.Set("content_group_id", contentGroupID)
		q.Set("page_size", "100")
		if tok != "" {
			q.Set("page_token", tok)
		}
		raw, status, err := c.Get(ctx, "/contents", q)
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
	if all == nil {
		return []map[string]any{}, nil
	}
	return all, nil
}
