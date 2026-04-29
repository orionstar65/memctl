package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuildUpdateCollectionGroupBody(t *testing.T) {
	id := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	t.Run("both fields", func(t *testing.T) {
		d := "New name"
		ids := []string{"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"}
		raw, err := BuildUpdateCollectionGroupBody(id, &d, &ids)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		if m["collection_group_id"] != id {
			t.Fatalf("collection_group_id: %v", m["collection_group_id"])
		}
		mask, ok := m["update_mask"].(map[string]any)
		if !ok {
			t.Fatalf("update_mask type")
		}
		paths, ok := mask["paths"].([]any)
		if !ok || len(paths) != 2 {
			t.Fatalf("paths: %v", paths)
		}
	})
	t.Run("neither field errors", func(t *testing.T) {
		_, err := BuildUpdateCollectionGroupBody(id, nil, nil)
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "at least one") {
			t.Fatalf("err: %v", err)
		}
	})
}

func TestBuildCreateInsightsBody(t *testing.T) {
	t.Run("empty becomes {}", func(t *testing.T) {
		b, err := BuildCreateInsightsBody(nil)
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != "{}" {
			t.Fatalf("got %s", b)
		}
	})
	t.Run("wraps object under data", func(t *testing.T) {
		cfg := []byte(`{"parameters":{"generate_example_questions":true}}`)
		b, err := BuildCreateInsightsBody(cfg)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		data, ok := m["data"].(map[string]any)
		if !ok {
			t.Fatalf("data: %v", m["data"])
		}
		params, ok := data["parameters"].(map[string]any)
		if !ok || params["generate_example_questions"] != true {
			t.Fatalf("nested: %v", data)
		}
	})
}

func TestListAllInsightsCollectionGroupsPagination(t *testing.T) {
	var pages int
	mux := http.NewServeMux()
	mux.HandleFunc("/api/insights/v1alpha1/collection-groups", func(w http.ResponseWriter, r *http.Request) {
		pages++
		w.Header().Set("Content-Type", "application/json")
		if pages == 1 {
			_, _ = w.Write([]byte(`{"items":[{"id":"one"}],"next_page_token":"p2"}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"two"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	ctx := t.Context()
	items, err := c.ListAllInsightsCollectionGroups(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if pages != 2 {
		t.Fatalf("server pages: got %d want 2", pages)
	}
	if len(items) != 2 {
		t.Fatalf("items len: %d", len(items))
	}
}
