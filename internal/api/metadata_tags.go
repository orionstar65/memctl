package api

import (
	"context"
	"encoding/json"
	"net/url"
)

// BatchUpdateUserDefinedMetadataContentAssociations PATCH .../user-defined-metadata-content-associations
func (c *Client) BatchUpdateUserDefinedMetadataContentAssociations(ctx context.Context, body []byte) (map[string]any, error) {
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, err
	}
	cid := StringField(root, "collection_id", "collectionId")
	if cid == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing collection_id in body"}
	}
	path := "/collections/" + url.PathEscape(cid) + "/user-defined-metadata-content-associations"
	raw, status, err := c.PatchJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// ListUserDefinedMetadataContentAssociations returns one page.
func (c *Client) ListUserDefinedMetadataContentAssociations(ctx context.Context, collectionID string, q url.Values) ([]byte, error) {
	path := "/collections/" + url.PathEscape(collectionID) + "/user-defined-metadata-content-associations"
	raw, status, err := c.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllUserDefinedMetadataContentAssociations follows pagination.
func (c *Client) ListAllUserDefinedMetadataContentAssociations(ctx context.Context, collectionID string, q url.Values) ([]map[string]any, error) {
	if q == nil {
		q = url.Values{}
	}
	var all []map[string]any
	tok := ""
	for {
		q2 := cloneURLValues(q)
		q2.Set("page_size", "100")
		if tok != "" {
			q2.Set("page_token", tok)
		}
		raw, err := c.ListUserDefinedMetadataContentAssociations(ctx, collectionID, q2)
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

// SyncCollectionMetadataFields POST .../user-defined-metadata-fields:syncMetadata
func (c *Client) SyncCollectionMetadataFields(ctx context.Context, collectionID string, body []byte) (map[string]any, error) {
	path := "/collections/" + url.PathEscape(collectionID) + "/user-defined-metadata-fields:syncMetadata"
	raw, status, err := c.PostJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// SyncCollectionMetadataQueryExtraction POST .../user-defined-metadata-fields:syncMetadataQueryExtraction
func (c *Client) SyncCollectionMetadataQueryExtraction(ctx context.Context, collectionID string, body []byte) (map[string]any, error) {
	path := "/collections/" + url.PathEscape(collectionID) + "/user-defined-metadata-fields:syncMetadataQueryExtraction"
	raw, status, err := c.PostJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}
