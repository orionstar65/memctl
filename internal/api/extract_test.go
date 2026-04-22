package api

import "testing"

func TestExtractCollectionID_prefersCollectionIDOverKDSuccession(t *testing.T) {
	// If kd_succession_id equals knowledge_domain_id, we must still return the
	// real collection_id for memctl collections create stdout and downstream
	// GetCollection / sources list.
	raw := []byte(`{"data":{"knowledge_domain_id":"domain-1","collection_id":"coll-1","kd_succession_id":"domain-1"}}`)
	if got := ExtractCollectionID(raw); got != "coll-1" {
		t.Fatalf("ExtractCollectionID: got %q, want coll-1", got)
	}
	if got := ExtractKnowledgeDomainID(raw); got != "domain-1" {
		t.Fatalf("ExtractKnowledgeDomainID: got %q, want domain-1", got)
	}
}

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
