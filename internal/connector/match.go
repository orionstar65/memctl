package connector

import (
	"net/url"
	"strings"
)

// MatchServiceID finds an org service client UUID whose authority matches the URL host.
func MatchServiceID(services []map[string]any, sourceURL string) string {
	u, err := url.Parse(sourceURL)
	if err != nil {
		return ""
	}
	wantHost := strings.ToLower(u.Hostname())
	for _, svc := range services {
		auth := authorityFromService(svc)
		if auth == "" {
			continue
		}
		if strings.EqualFold(strings.TrimPrefix(auth, "www."), strings.TrimPrefix(wantHost, "www.")) ||
			strings.EqualFold(auth, wantHost) {
			return serviceIDFromService(svc)
		}
	}
	return ""
}

func stringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

func authorityFromService(m map[string]any) string {
	if d, ok := m["data"].(map[string]any); ok {
		if s, ok := d["authority"].(string); ok {
			return s
		}
	}
	return stringField(m, "authority")
}

func serviceIDFromService(m map[string]any) string {
	if d, ok := m["data"].(map[string]any); ok {
		if s, ok := d["service_id"].(string); ok {
			return s
		}
	}
	return stringField(m, "service_id", "serviceId", "id")
}
