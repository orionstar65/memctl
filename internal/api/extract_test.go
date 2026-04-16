package api

import "testing"

func TestDomainIngestionWatchComplete_numericWorkflowSucceeded(t *testing.T) {
	dom := map[string]any{
		"data": map[string]any{
			"status":              "CONTENT_READY",
			"workflow_status":     float64(2),
			"knowledge_domain_id": "kid-1",
		},
	}
	if !DomainIngestionWatchComplete(dom) {
		t.Fatal("expected complete when workflow_status is numeric SUCCEEDED")
	}
}

func TestDomainIngestionWatchComplete_emptyWorkflowContentReady(t *testing.T) {
	dom := map[string]any{
		"data": map[string]any{
			"status":              "CONTENT_READY",
			"knowledge_domain_id": "kid-1",
		},
	}
	if !DomainIngestionWatchComplete(dom) {
		t.Fatal("expected complete when status is CONTENT_READY and workflow unset")
	}
}

func TestDomainIngestionWatchComplete_runningWorkflow(t *testing.T) {
	dom := map[string]any{
		"data": map[string]any{
			"status":              "CONTENT_IDENTIFIED",
			"workflow_status":     float64(1),
			"knowledge_domain_id": "kid-1",
		},
	}
	if DomainIngestionWatchComplete(dom) {
		t.Fatal("expected not complete when workflow is RUNNING")
	}
}
