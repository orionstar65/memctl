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

func TestPageItems_ListCollectionsResponseItems(t *testing.T) {
	raw := []byte(`{"metadata":{},"items":[{"metadata":{},"data":{"collection_id":"cid-1"}}],"nextPageToken":""}`)
	items, _, err := PageItems(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items: %+v", items)
	}
	d := UnwrapData(items[0])
	if StringField(d, "collection_id", "collectionId", "id") != "cid-1" {
		t.Fatalf("unwrap: %+v", items[0])
	}
}

func TestPageItems_EmptyCollectionsDoesNotHideItems(t *testing.T) {
	raw := []byte(`{"collections":[],"items":[{"data":{"collection_id":"x"}}]}`)
	items, _, err := PageItems(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %+v", items)
	}
}

func TestPageItems_NestedDataObject(t *testing.T) {
	raw := []byte(`{"data":{"items":[{"data":{"collection_id":"nested"}}]}}`)
	items, _, err := PageItems(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items: %+v", items)
	}
}
