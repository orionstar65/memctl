package service

import (
	"encoding/json"
	"fmt"
)

// NextVersionSpec is the payload for domains:createNextVersionWithSources.
type NextVersionSpec struct {
	DisplayName               string
	CollectionID              string
	AncestorKnowledgeDomainID string
	CodeName                  string
	Mode                      string
	Sources                   []SourceInput
}

// BuildNextVersionBody builds JSON for POST /domains:createNextVersionWithSources.
func BuildNextVersionBody(spec NextVersionSpec) ([]byte, error) {
	if spec.CollectionID == "" || spec.AncestorKnowledgeDomainID == "" {
		return nil, fmt.Errorf("collection id and ancestor knowledge domain id are required")
	}
	if len(spec.Sources) == 0 {
		return nil, fmt.Errorf("at least one source URL is required")
	}
	if err := ValidateCodeName(spec.CodeName); err != nil {
		return nil, err
	}
	mode := spec.Mode
	if mode == "" {
		mode = "INGEST_CHANGED_CONTENTS"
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
			"display_name":     spec.DisplayName,
			"kd_succession_id": spec.CollectionID,
			"labels": map[string]string{
				"code_name": spec.CodeName,
			},
			"sources": srcObjs,
		},
		"ancestor_knowledge_domain_id": spec.AncestorKnowledgeDomainID,
		"mode":                         mode,
	}
	return json.Marshal(body)
}
