package api

import (
	"encoding/json"
)

// UnwrapData returns m["data"] as a map when present, otherwise m.
func UnwrapData(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	if d, ok := m["data"].(map[string]any); ok {
		return d
	}
	return m
}

// ExtractKnowledgeDomainID finds a domain id in a create-domain response payload.
func ExtractKnowledgeDomainID(raw []byte) string {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return ""
	}
	d := UnwrapData(root)
	return StringField(d,
		"knowledge_domain_id", "knowledgeDomainId",
	)
}

// ExtractCollectionID finds collection id in a create-domain response payload.
func ExtractCollectionID(raw []byte) string {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return ""
	}
	d := UnwrapData(root)
	return StringField(d,
		"kd_succession_id", "collection_id", "collectionId",
	)
}

// DomainWorkflowTerminal reports whether workflow_status looks finished.
func DomainWorkflowTerminal(workflow string) bool {
	switch workflow {
	case "WF_COMPLETED", "WF_FAILED", "WF_CANCELLED", "WF_TERMINATED", "WF_TIMED_OUT":
		return true
	default:
		return false
	}
}

// DomainWorkflowRunning returns true for in-progress workflow states.
func DomainWorkflowRunning(workflow string) bool {
	return workflow == "WF_RUNNING" || workflow == "" || workflow == "WF_UNKNOWN"
}
