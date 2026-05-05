package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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
	if status < 400 {
		return raw, nil
	}
	first := &StatusError{StatusCode: status, Body: string(raw)}
	if !listAssociationsAllowAlternateMethod(status) {
		return nil, first
	}
	if raw2, st2, err2 := c.PostURLEncoded(ctx, path, q); err2 == nil {
		if st2 < 400 {
			return raw2, nil
		}
	} else {
		return nil, err2
	}
	jsonBody, jerr := buildListUserDefinedMetadataContentAssociationsRequestJSON(collectionID, q)
	if jerr != nil {
		return nil, first
	}
	for _, suffix := range []string{":ListUserDefinedMetadataContentAssociations", ":list"} {
		raw2, st2, err2 := c.PostJSON(ctx, path+suffix, jsonBody)
		if err2 != nil {
			return nil, err2
		}
		if st2 < 400 {
			return raw2, nil
		}
		if st2 != http.StatusNotFound {
			return nil, &StatusError{StatusCode: st2, Body: string(raw2)}
		}
	}
	return nil, first
}

// listAssociationsAllowAlternateMethod gates POST fallbacks. Do not retry client errors that are unlikely to be HTTP-shape issues.
func listAssociationsAllowAlternateMethod(status int) bool {
	if status < 400 || status >= 500 {
		return false
	}
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusTooManyRequests:
		return false
	default:
		return true
	}
}

// buildListUserDefinedMetadataContentAssociationsRequestJSON encodes a ListUserDefinedMetadataContentAssociationsRequest
// in proto3 JSON (camelCase) for POST :list / custom bindings.
func buildListUserDefinedMetadataContentAssociationsRequestJSON(collectionID string, q url.Values) ([]byte, error) {
	m := map[string]any{
		"collectionId": collectionID,
		"pageSize":     int32(100),
	}
	if s := firstQuery(q, "page_size", "pageSize"); s != "" {
		if n, err := strconv.ParseInt(s, 10, 32); err == nil {
			m["pageSize"] = int32(n)
		}
	}
	if pt := firstQuery(q, "page_token", "pageToken"); pt != "" {
		m["pageToken"] = pt
	}
	if v := firstQuery(q, "metadata_field_name", "metadataFieldName"); v != "" {
		m["metadataFieldName"] = v
	}
	if v := firstQuery(q, "metadata_field_value", "metadataFieldValue"); v != "" {
		m["metadataFieldValue"] = v
	}
	if cf := buildContentFilterFromQuery(q); len(cf) > 0 {
		m["contentFilter"] = cf
	}
	return json.Marshal(m)
}

func firstQuery(q url.Values, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(q.Get(k)); v != "" {
			return v
		}
	}
	return ""
}

func buildContentFilterFromQuery(q url.Values) map[string]any {
	var cid, csl string
	for key, vs := range q {
		if len(vs) == 0 {
			continue
		}
		v := strings.TrimSpace(vs[0])
		if v == "" {
			continue
		}
		switch key {
		case "contentFilter.contentId", "content_filter.content_id":
			cid = v
		case "contentFilter.contentSourceLocation", "content_filter.content_source_location":
			csl = v
		}
	}
	if cid == "" && csl == "" {
		return nil
	}
	// oneof: prefer explicit content id
	if cid != "" {
		return map[string]any{"contentId": cid}
	}
	return map[string]any{"contentSourceLocation": csl}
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
