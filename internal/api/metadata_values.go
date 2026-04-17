package api

import (
	"context"
	"net/url"
)

// CreateUserDefinedMetadataFieldValue POST .../user-defined-metadata-fields/{fid}/values
func (c *Client) CreateUserDefinedMetadataFieldValue(ctx context.Context, body []byte) (map[string]any, error) {
	cid, err := jsonDataStringField(body, "collection_id", "collectionId")
	if err != nil || cid == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.collection_id in body"}
	}
	udm, err := jsonDataStringField(body, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
	if err != nil || udm == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.user_defined_metadata_field_id in body"}
	}
	path := "/collections/" + url.PathEscape(cid) +
		"/user-defined-metadata-fields/" + url.PathEscape(udm) + "/values"
	raw, status, err := c.PostJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// GetUserDefinedMetadataFieldValue GET .../values/{valueID}
func (c *Client) GetUserDefinedMetadataFieldValue(ctx context.Context, collectionID, udmFieldID, valueID string) (map[string]any, error) {
	path := udmValuePath(collectionID, udmFieldID, valueID)
	raw, status, err := c.Get(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// ListUserDefinedMetadataFieldValues returns one page.
func (c *Client) ListUserDefinedMetadataFieldValues(ctx context.Context, collectionID, udmFieldID string, q url.Values) ([]byte, error) {
	path := "/collections/" + url.PathEscape(collectionID) +
		"/user-defined-metadata-fields/" + url.PathEscape(udmFieldID) + "/values"
	raw, status, err := c.Get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllUserDefinedMetadataFieldValues follows pagination.
func (c *Client) ListAllUserDefinedMetadataFieldValues(ctx context.Context, collectionID, udmFieldID string, q url.Values) ([]map[string]any, error) {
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
		raw, err := c.ListUserDefinedMetadataFieldValues(ctx, collectionID, udmFieldID, q2)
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

// UpdateUserDefinedMetadataFieldValue PATCH .../values/{valueID}
func (c *Client) UpdateUserDefinedMetadataFieldValue(ctx context.Context, body []byte) (map[string]any, error) {
	cid, err := jsonDataStringField(body, "collection_id", "collectionId")
	if err != nil || cid == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.collection_id in body"}
	}
	udm, err := jsonDataStringField(body, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
	if err != nil || udm == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.user_defined_metadata_field_id in body"}
	}
	vid, err := jsonDataStringField(body, "user_defined_metadata_field_value_id", "userDefinedMetadataFieldValueId")
	if err != nil || vid == "" {
		return nil, &StatusError{StatusCode: 400, Body: "missing data.user_defined_metadata_field_value_id in body"}
	}
	path := udmValuePath(cid, udm, vid)
	raw, status, err := c.PatchJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// DeleteUserDefinedMetadataFieldValue DELETE .../values/{valueID}
func (c *Client) DeleteUserDefinedMetadataFieldValue(ctx context.Context, collectionID, udmFieldID, valueID string) error {
	path := udmValuePath(collectionID, udmFieldID, valueID)
	raw, status, err := c.Delete(ctx, path)
	if err != nil {
		return err
	}
	if status >= 400 {
		return &StatusError{StatusCode: status, Body: string(raw)}
	}
	return nil
}

func udmValuePath(collectionID, udmFieldID, valueID string) string {
	return "/collections/" + url.PathEscape(collectionID) +
		"/user-defined-metadata-fields/" + url.PathEscape(udmFieldID) +
		"/values/" + url.PathEscape(valueID)
}

// UDMValueDataFromItem unwraps a field value list item.
func UDMValueDataFromItem(item map[string]any) map[string]any {
	if item == nil {
		return nil
	}
	if d, ok := item["data"].(map[string]any); ok {
		return d
	}
	return UnwrapData(item)
}
