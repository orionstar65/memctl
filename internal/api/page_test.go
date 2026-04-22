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

func TestPageItems_ContentGroupsItemsAsIDKeyedObject(t *testing.T) {
	// API may return `items` as a map of id -> {data, metadata}, not a JSON array.
	raw := []byte(`{"metadata":{"uuid":"b01e"},"items":{"03a710c7-7511-44ec-b8dc-c8d6ce82de6d":{"data":{"content_group_id":"03a710c7-7511-44ec-b8dc-c8d6ce82de6d","knowledge_domain_id":"5397f7a6-02ac-452b-9e0c-1ccda177110c"},"metadata":{"create_time":"2026-04-22T19:24:58.451652Z"}}}}`)
	items, _, err := PageItems(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items: %+v", items)
	}
	d := UnwrapData(items[0])
	if StringField(d, "content_group_id", "contentGroupId", "id") != "03a710c7-7511-44ec-b8dc-c8d6ce82de6d" {
		t.Fatalf("unwrap: %+v", items[0])
	}
}
