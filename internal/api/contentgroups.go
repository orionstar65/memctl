package api

import (
	"context"
	"net/url"
)

// GetContentGroup returns GET /content-groups/{contentGroupID} (full resource, decoded).
// List content-groups under a domain may omit display_name, content_statuses, and other fields; use this to enrich.
func (c *Client) GetContentGroup(ctx context.Context, contentGroupID string) (map[string]any, error) {
	path := "/content-groups/" + url.PathEscape(contentGroupID)
	raw, status, err := c.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// EnrichContentGroupsInPlace replaces sparse list entries with GetContentGroup where possible.
func (c *Client) EnrichContentGroupsInPlace(ctx context.Context, groups []map[string]any) {
	for i := range groups {
		cgID := StringField(UnwrapData(groups[i]), "content_group_id", "contentGroupId", "id")
		if cgID == "" {
			continue
		}
		if full, err := c.GetContentGroup(ctx, cgID); err == nil && full != nil {
			groups[i] = full
		}
	}
}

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
