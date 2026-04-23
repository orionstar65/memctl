package api

import (
	"context"
	"fmt"
	"net/url"
)

// ListCollections returns one page of GET /collections (raw JSON).
func (c *Client) ListCollections(ctx context.Context, pageToken string) ([]byte, error) {
	q := url.Values{}
	q.Set("page_size", "100")
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	raw, status, err := c.Get(ctx, "/collections", q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllCollections follows pagination until no next token remains.
func (c *Client) ListAllCollections(ctx context.Context) ([]map[string]any, error) {
	var all []map[string]any
	tok := ""
	for {
		raw, err := c.ListCollections(ctx, tok)
		if err != nil {
			return nil, err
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

// GetCollection returns GET /collections/{collectionID}.
func (c *Client) GetCollection(ctx context.Context, collectionID string) (map[string]any, error) {
	raw, status, err := c.Get(ctx, "/collections/"+url.PathEscape(collectionID), nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// GetCollectionActiveDomain returns GET /collections/{collectionID}/domain.
func (c *Client) GetCollectionActiveDomain(ctx context.Context, collectionID string) (map[string]any, error) {
	raw, status, err := c.Get(ctx, "/collections/"+url.PathEscape(collectionID)+"/domain", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// CollectionShow aggregates collection, active domain, and content groups for display.
func (c *Client) CollectionShow(ctx context.Context, collectionID string) (map[string]any, error) {
	col, err := c.GetCollection(ctx, collectionID)
	if err != nil {
		return nil, err
	}
	dom, err := c.GetCollectionActiveDomain(ctx, collectionID)
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"collection":    col,
		"active_domain": dom,
	}
	domainID, err := DomainIDFromCollectionDomain(dom)
	if err != nil {
		return out, nil
	}
	groups, err := c.ListAllContentGroups(ctx, domainID)
	if err != nil {
		return nil, err
	}
	c.EnrichContentGroupsInPlace(ctx, groups)
	out["content_groups"] = groups
	return out, nil
}

// DomainDisplayNameForNextVersion picks the display name to send in
// domains:createNextVersionWithSources. GET /collections/{id} returns KnowledgeCollection,
// which has no display_name field; the friendly name lives on the active domain
// (GET /collections/{id}/domain).
func DomainDisplayNameForNextVersion(collection, activeDomain map[string]any, collectionID string) string {
	if d := StringField(UnwrapData(activeDomain), "display_name", "displayName"); d != "" {
		return d
	}
	if d := StringField(UnwrapData(collection), "display_name", "displayName"); d != "" {
		return d
	}
	return collectionID
}

// DomainIDFromCollectionDomain extracts knowledge domain id from active-domain response.
func DomainIDFromCollectionDomain(m map[string]any) (string, error) {
	if m == nil {
		return "", fmt.Errorf("nil domain")
	}
	// unwrap common "data" / "domain" wrappers
	if d, ok := m["data"].(map[string]any); ok {
		m = d
	}
	id := StringField(m, "knowledge_domain_id", "knowledgeDomainId", "id")
	if id == "" {
		return "", fmt.Errorf("could not find knowledge domain id in response")
	}
	return id, nil
}
