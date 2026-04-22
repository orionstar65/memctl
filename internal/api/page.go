package api

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// Some Knowledge API list endpoints return repeated fields as a JSON object keyed by
// resource id (protobuf map), not a JSON array. findSliceOfMaps only picked up []any.
var knowledgeResourceIDKey = regexp.MustCompile(
	`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
)

// mapKeyedResourcesToSlice converts { "<uuid>": { ... }, ... } to a slice of the value maps.
// Returns nil if the object does not look like an id-keyed list (e.g. {"data":..., "metadata":...}).
func mapKeyedResourcesToSlice(m map[string]any) []map[string]any {
	if len(m) == 0 {
		return nil
	}
	out := make([]map[string]any, 0, len(m))
	for k, v := range m {
		if !knowledgeResourceIDKey.MatchString(k) {
			return nil
		}
		row, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		out = append(out, row)
	}
	return out
}

// PageItems extracts list items and an optional next page token from a listCollections-style JSON payload.
func PageItems(raw []byte) (items []map[string]any, next string, err error) {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, "", err
	}
	items = findSliceOfMaps(root)
	next = findNextToken(root)
	return items, next, nil
}

func findSliceOfMaps(root map[string]any) []map[string]any {
	if root == nil {
		return nil
	}
	// Prefer "items" first: ListCollectionsResponse and similar protos use `items`, not `collections`.
	// Do not return on an empty `collections`/`data` array — some gateways include both an empty
	// `collections` and a populated `items`, and stopping early would drop rows.
	for _, key := range []string{"items", "collections", "data", "results", "activeDomains", "contentGroups", "contents", "services", "metadataFields", "metadata_fields"} {
		v, ok := root[key]
		if !ok {
			continue
		}
		if arr, ok := v.([]any); ok {
			if out := sliceOfMapsFromArray(arr); len(out) > 0 {
				return out
			}
			continue
		}
		if m, ok := v.(map[string]any); ok {
			// e.g. ListContentGroupsResponse: items { "<id>": ContentGroup, ... }
			if key == "items" || key == "contentGroups" {
				if out := mapKeyedResourcesToSlice(m); len(out) > 0 {
					return out
				}
			}
			if nested := findSliceOfMaps(m); len(nested) > 0 {
				return nested
			}
		}
	}
	return nil
}

func sliceOfMapsFromArray(arr []any) []map[string]any {
	out := make([]map[string]any, 0, len(arr))
	for _, el := range arr {
		if m, ok := el.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func findNextToken(root map[string]any) string {
	for _, key := range []string{"next_page_token", "nextPageToken", "page_token", "nextToken"} {
		if v, ok := root[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

// DecodeObject unmarshals a single JSON object response.
func DecodeObject(raw []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// StringField returns the first non-empty string among common protobuf JSON / camelCase keys.
func StringField(m map[string]any, snakeKeys ...string) string {
	for _, k := range snakeKeys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

// ErrUnexpectedType is used when a response shape does not match expectations.
var ErrUnexpectedType = fmt.Errorf("unexpected json shape")
