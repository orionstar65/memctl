package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// CreateUserDefinedMetadataField POST .../collections/{cid}/user-defined-metadata-fields
func (c *Client) CreateUserDefinedMetadataField(ctx context.Context, body []byte) (map[string]any, error) {
	cid, err := jsonDataStringField(body, "collection_id", "collectionId")
	if err != nil || cid == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.collection_id in body"}
	}
	path := "/collections/" + url.PathEscape(cid) + "/user-defined-metadata-fields"
	raw, status, err := c.PostJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// GetUserDefinedMetadataField GET .../user-defined-metadata-fields/{udmID}
func (c *Client) GetUserDefinedMetadataField(ctx context.Context, collectionID, udmFieldID string) (map[string]any, error) {
	path := collectionUDMFieldPath(collectionID, udmFieldID)
	raw, status, err := c.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// ListUserDefinedMetadataFields returns one page.
func (c *Client) ListUserDefinedMetadataFields(ctx context.Context, collectionID string, q url.Values) ([]byte, error) {
	path := "/collections/" + url.PathEscape(collectionID) + "/user-defined-metadata-fields"
	raw, status, err := c.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllUserDefinedMetadataFields follows pagination.
func (c *Client) ListAllUserDefinedMetadataFields(ctx context.Context, collectionID string, q url.Values) ([]map[string]any, error) {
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
		raw, err := c.ListUserDefinedMetadataFields(ctx, collectionID, q2)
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

// UpdateUserDefinedMetadataField PATCH .../user-defined-metadata-fields/{id}
func (c *Client) UpdateUserDefinedMetadataField(ctx context.Context, body []byte) (map[string]any, error) {
	cid, err := jsonDataStringField(body, "collection_id", "collectionId")
	if err != nil || cid == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.collection_id in body"}
	}
	udm, err := jsonDataStringField(body, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
	if err != nil || udm == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.user_defined_metadata_field_id in body"}
	}
	path := collectionUDMFieldPath(cid, udm)
	raw, status, err := c.PatchJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// DeleteUserDefinedMetadataField DELETE .../user-defined-metadata-fields/{id}
func (c *Client) DeleteUserDefinedMetadataField(ctx context.Context, collectionID, udmFieldID string) error {
	path := collectionUDMFieldPath(collectionID, udmFieldID)
	raw, status, err := c.Delete(ctx, path)
	if err != nil {
		return err
	}
	if status >= 400 {
		return &StatusError{StatusCode: status, Body: string(raw)}
	}
	return nil
}

// ListCollectionsByMetadataField returns one page of GET /metadata-fields/{metadata_field_id}/collections
func (c *Client) ListCollectionsByMetadataField(ctx context.Context, metadataFieldID string, q url.Values) ([]byte, error) {
	path := "/metadata-fields/" + url.PathEscape(metadataFieldID) + "/collections"
	raw, status, err := c.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllCollectionIDsByMetadataField follows pagination for collection IDs subscribed to an org field.
func (c *Client) ListAllCollectionIDsByMetadataField(ctx context.Context, metadataFieldID string) ([]string, error) {
	var all []string
	tok := ""
	for {
		q := url.Values{}
		q.Set("page_size", "100")
		if tok != "" {
			q.Set("page_token", tok)
		}
		raw, err := c.ListCollectionsByMetadataField(ctx, metadataFieldID, q)
		if err != nil {
			return nil, err
		}
		ids, next, err := pageCollectionIDs(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, ids...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}

func collectionUDMFieldPath(collectionID, udmFieldID string) string {
	return "/collections/" + url.PathEscape(collectionID) + "/user-defined-metadata-fields/" + url.PathEscape(udmFieldID)
}

func jsonDataStringField(body []byte, snakeKey, camelKey string) (string, error) {
	var root map[string]any
	if err := json.Unmarshal(body, &root); err != nil {
		return "", err
	}
	data, _ := root["data"].(map[string]any)
	if data == nil {
		return "", fmt.Errorf("missing data")
	}
	return StringField(data, snakeKey, camelKey), nil
}

func pageCollectionIDs(raw []byte) (ids []string, next string, err error) {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, "", err
	}
	next = findNextToken(root)
	var arr []any
	for _, key := range []string{"collection_ids", "collectionIds"} {
		if v, ok := root[key]; ok {
			if a, ok := v.([]any); ok {
				arr = a
				break
			}
		}
	}
	for _, el := range arr {
		if s, ok := el.(string); ok {
			ids = append(ids, s)
		}
	}
	return ids, next, nil
}

// UDMFieldDataFromItem unwraps a collection UDM list item to the inner data map.
func UDMFieldDataFromItem(item map[string]any) map[string]any {
	if item == nil {
		return nil
	}
	if d, ok := item["data"].(map[string]any); ok {
		return d
	}
	return UnwrapData(item)
}
