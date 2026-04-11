package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/connector"
)

func discoverConnector(ctx context.Context, client *api.Client, rootURL, serviceIDOverride string) ([]string, error) {
	var sid string
	if strings.TrimSpace(serviceIDOverride) != "" {
		sid = strings.TrimSpace(serviceIDOverride)
	} else {
		raw, err := client.ListOrgServices(ctx)
		if err != nil {
			return nil, err
		}
		items, _, err := api.PageItems(raw)
		if err != nil {
			return nil, err
		}
		sid = connector.MatchServiceID(items, rootURL)
		if sid == "" {
			return nil, fmt.Errorf("no org service integration matched for %q; pass --connector with a service_id", rootURL)
		}
	}
	body, err := json.Marshal(map[string]any{
		"source_location": rootURL,
	})
	if err != nil {
		return nil, err
	}
	raw, err := client.PullConnectorContents(ctx, sid, body)
	if err != nil {
		return nil, err
	}
	return extractURLsFromConnectorJSON(raw), nil
}

func extractURLsFromConnectorJSON(raw []byte) []string {
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil
	}
	seen := make(map[string]struct{})
	var walk func(v any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			for k, child := range t {
				lower := strings.ToLower(k)
				if lower == "source_location" || lower == "uri" || lower == "url" || lower == "href" || lower == "file_uri" || lower == "fileuri" {
					if s, ok := child.(string); ok && looksLikeLocation(s) {
						if _, ok := seen[s]; !ok {
							seen[s] = struct{}{}
						}
					}
				}
				walk(child)
			}
		case []any:
			for _, el := range t {
				walk(el)
			}
		case string:
			if looksLikeLocation(t) {
				if _, ok := seen[t]; !ok {
					seen[t] = struct{}{}
				}
			}
		}
	}
	walk(root)
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	return dedupe(out)
}

func looksLikeLocation(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return false
	}
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return true
	}
	if strings.HasPrefix(s, "s3://") || strings.HasPrefix(s, "gs://") || strings.HasPrefix(s, "file://") {
		return true
	}
	if u, err := url.Parse(s); err == nil && u.Host != "" && strings.Contains(s, "://") {
		return true
	}
	return false
}
