package api

import (
	"context"
	"net/url"
)

// CreateDomainWithSources calls POST /domains:createWithSources.
func (c *Client) CreateDomainWithSources(ctx context.Context, body []byte) ([]byte, error) {
	raw, status, err := c.PostJSON(ctx, "/domains:createWithSources", body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// CreateNextVersionWithSources calls POST /domains:createNextVersionWithSources.
func (c *Client) CreateNextVersionWithSources(ctx context.Context, body []byte) ([]byte, error) {
	raw, status, err := c.PostJSON(ctx, "/domains:createNextVersionWithSources", body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// SetActiveDomain calls PATCH /collections/{collectionID}/domain:setActive.
func (c *Client) SetActiveDomain(ctx context.Context, collectionID string, body []byte) ([]byte, error) {
	path := "/collections/" + url.PathEscape(collectionID) + "/domain:setActive"
	raw, status, err := c.PatchJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// RestoreActiveDomain calls PATCH /collections/{collectionID}/domain:restoreActive.
func (c *Client) RestoreActiveDomain(ctx context.Context, collectionID string, body []byte) ([]byte, error) {
	path := "/collections/" + url.PathEscape(collectionID) + "/domain:restoreActive"
	raw, status, err := c.PatchJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// DeleteCollection calls DELETE /collections/{collectionID}.
func (c *Client) DeleteCollection(ctx context.Context, collectionID string) error {
	raw, status, err := c.Delete(ctx, "/collections/"+url.PathEscape(collectionID))
	if err != nil {
		return err
	}
	if status >= 400 {
		return &StatusError{StatusCode: status, Body: string(raw)}
	}
	_ = raw
	return nil
}
