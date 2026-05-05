package metadata

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bitbucket.org/pryoninc/memctl/internal/api"
)

func TestEnsureCollectionFieldDefaultsDescription(t *testing.T) {
	const (
		collectionID = "11111111-1111-1111-1111-111111111111"
		fieldID      = "22222222-2222-2222-2222-222222222222"
	)

	var postBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == api.AccessRESTPrefix+"/metadata-fields":
			_, _ = w.Write([]byte(`{"items":[{"data":{"metadata_field_id":"22222222-2222-2222-2222-222222222222","db_field_name":"email_subject","display_field_name":"Email: Subject","data_type":"STRING","is_array":false}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == api.KnowledgeRESTPrefix+"/collections/"+collectionID+"/user-defined-metadata-fields":
			_, _ = w.Write([]byte(`{"items":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == api.KnowledgeRESTPrefix+"/collections/"+collectionID+"/user-defined-metadata-fields":
			if err := json.NewDecoder(r.Body).Decode(&postBody); err != nil {
				t.Fatalf("decode POST body: %v", err)
			}
			_, _ = w.Write([]byte(`{"data":{"user_defined_metadata_field_id":"33333333-3333-3333-3333-333333333333"}}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
		}
	}))
	defer srv.Close()

	client := &api.Client{BaseURL: srv.URL, HTTP: srv.Client()}
	err := ensureCollectionField(context.Background(), client, collectionID, ManifestCollectionField{Ref: "email_subject"}, ManifestOrgField{
		Name:        "email_subject",
		DisplayName: "Email: Subject",
	})
	if err != nil {
		t.Fatal(err)
	}

	data, _ := postBody["data"].(map[string]any)
	if got := data["metadata_field_id"]; got != fieldID {
		t.Fatalf("metadata_field_id = %v, want %s", got, fieldID)
	}
	if got := data["description"]; got != "Email: Subject" {
		t.Fatalf("description = %v, want fallback display name", got)
	}
}
