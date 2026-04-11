package api

import (
	"testing"
)

func TestPageItems_Collections(t *testing.T) {
	raw := []byte(`{"collections":[{"collection_id":"a","display_name":"A"}],"next_page_token":"tok1"}`)
	items, next, err := PageItems(raw)
	if err != nil {
		t.Fatal(err)
	}
	if next != "tok1" {
		t.Fatalf("next: %q", next)
	}
	if len(items) != 1 || items[0]["collection_id"] != "a" {
		t.Fatalf("items: %+v", items)
	}
}
