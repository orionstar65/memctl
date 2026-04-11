package api

import (
	"encoding/json"
	"fmt"
)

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
	for _, key := range []string{"collections", "data", "items", "results", "activeDomains", "contentGroups", "contents", "services"} {
		if v, ok := root[key]; ok {
			if arr, ok := v.([]any); ok {
				out := make([]map[string]any, 0, len(arr))
				for _, el := range arr {
					if m, ok := el.(map[string]any); ok {
						out = append(out, m)
					}
				}
				if len(out) > 0 || key == "collections" || key == "data" {
					return out
				}
			}
		}
	}
	return nil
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
