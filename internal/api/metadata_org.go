package api

import (
	"context"
	"net/url"
)

// CreateMetadataField POST /metadata-fields (org-level).
func (c *Client) CreateMetadataField(ctx context.Context, body []byte) (map[string]any, error) {
	raw, status, err := c.PostAccessJSON(ctx, "/metadata-fields", body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// GetMetadataField GET /metadata-fields/{id}.
func (c *Client) GetMetadataField(ctx context.Context, metadataFieldID string) (map[string]any, error) {
	path := "/metadata-fields/" + url.PathEscape(metadataFieldID)
	raw, status, err := c.GetAccess(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// GetSystemMetadataField GET /system-metadata-fields/{id}.
func (c *Client) GetSystemMetadataField(ctx context.Context, metadataFieldID string) (map[string]any, error) {
	path := "/system-metadata-fields/" + url.PathEscape(metadataFieldID)
	raw, status, err := c.GetAccess(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// ListMetadataFields returns one page of GET /metadata-fields.
func (c *Client) ListMetadataFields(ctx context.Context, q url.Values) ([]byte, error) {
	raw, status, err := c.GetAccess(ctx, "/metadata-fields", q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllMetadataFields follows pagination for org metadata fields.
func (c *Client) ListAllMetadataFields(ctx context.Context, q url.Values) ([]map[string]any, error) {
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
		raw, err := c.ListMetadataFields(ctx, q2)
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

// ListSystemMetadataFields returns one page of GET /system-metadata-fields.
func (c *Client) ListSystemMetadataFields(ctx context.Context, q url.Values) ([]byte, error) {
	raw, status, err := c.GetAccess(ctx, "/system-metadata-fields", q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllSystemMetadataFields returns all system metadata fields (single page or paginated if the API adds tokens later).
func (c *Client) ListAllSystemMetadataFields(ctx context.Context, q url.Values) ([]map[string]any, error) {
	if q == nil {
		q = url.Values{}
	}
	var all []map[string]any
	tok := ""
	for {
		q2 := cloneURLValues(q)
		if tok != "" {
			q2.Set("page_token", tok)
		}
		raw, err := c.ListSystemMetadataFields(ctx, q2)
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

// UpdateMetadataField PATCH /metadata-fields/{metadata_field_id} (body includes data.metadata_field_id).
func (c *Client) UpdateMetadataField(ctx context.Context, metadataFieldID string, body []byte) (map[string]any, error) {
	path := "/metadata-fields/" + url.PathEscape(metadataFieldID)
	raw, status, err := c.PatchAccessJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return DecodeObject(raw)
}

// DeleteMetadataField DELETE /metadata-fields/{metadata_field_id}.
func (c *Client) DeleteMetadataField(ctx context.Context, metadataFieldID string) error {
	path := "/metadata-fields/" + url.PathEscape(metadataFieldID)
	raw, status, err := c.DeleteAccess(ctx, path)
	if err != nil {
		return err
	}
	if status >= 400 {
		return &StatusError{StatusCode: status, Body: string(raw)}
	}
	return nil
}

func cloneURLValues(q url.Values) url.Values {
	if q == nil {
		return url.Values{}
	}
	out := make(url.Values, len(q))
	for k, vs := range q {
		cp := make([]string, len(vs))
		copy(cp, vs)
		out[k] = cp
	}
	return out
}

// MetadataFieldDataFromItem unwraps a ListMetadataFields item or GetMetadataField response to the metadata field data map.
func MetadataFieldDataFromItem(item map[string]any) map[string]any {
	if item == nil {
		return nil
	}
	// List responses use GetMetadataFieldResponse { metadata, data }.
	if d, ok := item["data"].(map[string]any); ok {
		return d
	}
	return UnwrapData(item)
}

// MetadataFieldIDFromField extracts metadata_field_id from an org field payload (data or wrapped).
func MetadataFieldIDFromField(field map[string]any) string {
	if field == nil {
		return ""
	}
	return StringField(FieldDataMap(field), "metadata_field_id", "metadataFieldId")
}

// FieldDataMap returns the inner field data when present.
func FieldDataMap(field map[string]any) map[string]any {
	if field == nil {
		return nil
	}
	if d, ok := field["data"].(map[string]any); ok {
		return d
	}
	return field
}
