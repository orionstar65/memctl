package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"bitbucket.org/pryoninc/memctl/internal/connector"
)

// SourceInput is one URL to ingest.
type SourceInput struct {
	URL         string
	DisplayName string
	ServiceID   string
}

// CreateCollectionSpec is the user intent for domains:createWithSources.
type CreateCollectionSpec struct {
	Name        string
	Description string
	CodeName    string
	Sources     []SourceInput
}

// BuildCreateWithSourcesBody builds the JSON body for POST /domains:createWithSources.
func BuildCreateWithSourcesBody(spec CreateCollectionSpec) ([]byte, error) {
	if spec.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if len(spec.Sources) == 0 {
		return nil, fmt.Errorf("at least one --source is required")
	}
	srcObjs := make([]map[string]any, 0, len(spec.Sources))
	for _, s := range spec.Sources {
		dn := s.DisplayName
		if dn == "" {
			dn = defaultDisplayName(s.URL)
		}
		srcObjs = append(srcObjs, map[string]any{
			"source_location": s.URL,
			"display_name":    dn,
			"service_id":      s.ServiceID,
		})
	}
	body := map[string]any{
		"data": map[string]any{
			"display_name": spec.Name,
			"description":  spec.Description,
			"labels": map[string]string{
				"code_name": spec.CodeName,
			},
			"sources": srcObjs,
		},
	}
	return json.Marshal(body)
}

func defaultDisplayName(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	host := u.Hostname()
	if host == "" {
		return rawURL
	}
	path := strings.TrimSuffix(u.EscapedPath(), "/")
	if path == "" || path == "/" {
		return host
	}
	return host + path
}

// EnrichSourcesWithOrgServices sets service_id from org services when empty; ignores listing errors.
func EnrichSourcesWithOrgServices(ctx context.Context, client *api.Client, sources []SourceInput) []SourceInput {
	raw, err := client.ListOrgServices(ctx)
	if err != nil {
		return sources
	}
	items, _, err := api.PageItems(raw)
	if err != nil || len(items) == 0 {
		return sources
	}
	out := make([]SourceInput, len(sources))
	copy(out, sources)
	for i := range out {
		if out[i].ServiceID != "" {
			continue
		}
		out[i].ServiceID = connector.MatchServiceID(items, out[i].URL)
	}
	return out
}

// ValidateCodeName ensures Ge / Se / Br.
func ValidateCodeName(s string) error {
	switch strings.TrimSpace(s) {
	case "Ge", "Se", "Br":
		return nil
	default:
		return fmt.Errorf("code_name must be Ge, Se, or Br")
	}
}
