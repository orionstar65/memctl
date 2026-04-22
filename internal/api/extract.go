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
// Prefer collection_id over kd_succession_id: succession-lineage fields may
// mirror the knowledge domain id, which must not be used as the collection
// id for GetCollectionActiveDomain, activate, or sources list.
func ExtractCollectionID(raw []byte) string {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return ""
	}
	d := UnwrapData(root)
	return StringField(d,
		"collection_id", "collectionId", "kd_succession_id",
	)
}

// DomainWorkflowTerminal reports whether workflow_status looks finished.
func DomainWorkflowTerminal(workflow string) bool {
	switch workflow {
	case "WF_COMPLETED", "WF_FAILED", "WF_CANCELLED", "WF_TERMINATED", "WF_TIMED_OUT",
		"SUCCEEDED", "FAILED", "CANCELED", "TIMED_OUT", "TERMINATED":
		return true
	default:
		return false
	}
}

// DomainIngestionWatchComplete reports whether domain polling can stop after create/sync.
// workflow_status may be omitted, numeric (protobuf JSON), or string; some pipelines leave
// workflow empty while status is already CONTENT_READY.
func DomainIngestionWatchComplete(dom map[string]any) bool {
	if dom == nil {
		return false
	}
	d := UnwrapData(dom)
	wfStr := StringField(d, "workflow_status", "workflowStatus")
	if wfStr != "" {
		return DomainWorkflowTerminal(wfStr)
	}
	for _, key := range []string{"workflow_status", "workflowStatus"} {
		v, ok := d[key]
		if !ok {
			continue
		}
		n, ok := v.(float64)
		if !ok {
			continue
		}
		// WorkflowStatus: RUNNING=1; terminal 2–6 (SUCCEEDED…TERMINATED)
		if n >= 2 && n <= 6 {
			return true
		}
		if n == 1 {
			return false
		}
		break
	}
	st := StringField(d, "status")
	switch st {
	case "CONTENT_READY", "CONTENT_NOT_SUPPORTED", "DECOMMISSIONED":
		return true
	default:
		return false
	}
}

// DomainWorkflowRunning returns true for in-progress workflow states.
func DomainWorkflowRunning(workflow string) bool {
	return workflow == "WF_RUNNING" || workflow == "" || workflow == "WF_UNKNOWN"
}
