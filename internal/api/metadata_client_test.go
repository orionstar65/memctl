package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestMain(m *testing.M) {
	viper.Set("token", "test-token")
	os.Exit(m.Run())
}

func TestCreateMetadataField_requestURLAndBody(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"metadata_field_id":"mf-1","db_field_name":"dept"}}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	body := []byte(`{"data":{"db_field_name":"dept","display_field_name":"Dept","origin":"USER_DEFINED_METADATA"}}`)
	_, err := c.CreateMetadataField(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method %s want POST", gotMethod)
	}
	if gotPath != AccessRESTPrefix+"/metadata-fields" {
		t.Fatalf("path %s", gotPath)
	}
	if !strings.Contains(string(gotBody), "dept") {
		t.Fatalf("body %s", gotBody)
	}
}

func TestListAllMetadataFields_pagination(t *testing.T) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_, _ = w.Write([]byte(`{"items":[{"data":{"metadata_field_id":"a"}}],"next_page_token":"t2"}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"data":{"metadata_field_id":"b"}}]}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	items, err := c.ListAllMetadataFields(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len %d", len(items))
	}
}

func TestCreateUserDefinedMetadataField_request(t *testing.T) {
	var gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"user_defined_metadata_field_id":"udm-1"}}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	body := []byte(`{"data":{"collection_id":"col-1","metadata_field_id":"mf-1","display_field_name":"X"}}`)
	_, err := c.CreateUserDefinedMetadataField(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	want := KnowledgeRESTPrefix + "/collections/col-1/user-defined-metadata-fields"
	if gotPath != want {
		t.Fatalf("path %q want %q", gotPath, want)
	}
	if !strings.Contains(string(gotBody), "col-1") {
		t.Fatalf("body %s", gotBody)
	}
}

func TestCreateUserDefinedMetadataFieldValue_request(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"user_defined_metadata_field_value_id":"v1"}}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	body := []byte(`{"data":{"collection_id":"col-1","user_defined_metadata_field_id":"udm-1","value":"hello"}}`)
	_, err := c.CreateUserDefinedMetadataFieldValue(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	want := KnowledgeRESTPrefix + "/collections/col-1/user-defined-metadata-fields/udm-1/values"
	if gotPath != want {
		t.Fatalf("path %q want %q", gotPath, want)
	}
}

func TestListUserDefinedMetadataContentAssociations_queryUsesJSONNamesForContentFilter(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	q := url.Values{}
	q.Set("contentFilter.contentId", "d0687ea6-9304-4f23-858a-96d0b739d471")
	_, err := c.ListUserDefinedMetadataContentAssociations(context.Background(), "94382aa4-14e3-42db-afcd-efe2ca66dfb6", q)
	if err != nil {
		t.Fatal(err)
	}
	// gRPC-JSON: nested field paths use json= names (contentFilter, contentId).
	if !strings.Contains(gotQuery, "contentFilter.contentId=") {
		t.Fatalf("expected contentFilter.contentId in query, got %q", gotQuery)
	}
}

func TestListUserDefinedMetadataContentAssociations_fallbackPostForm(t *testing.T) {
	var nGET, nPOST int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			nGET++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"detail":"Request body is required"}`))
		case http.MethodPost:
			nPOST++
			ct := r.Header.Get("Content-Type")
			if !strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
				t.Fatalf("POST Content-Type: %q", ct)
			}
			b, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(b), "page_size=100") {
				t.Fatalf("expected form body with page_size, got %q", b)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[]}`))
		default:
			t.Fatalf("unexpected %s", r.Method)
		}
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	q := url.Values{}
	q.Set("page_size", "100")
	_, err := c.ListUserDefinedMetadataContentAssociations(context.Background(), "col-1", q)
	if err != nil {
		t.Fatal(err)
	}
	if nGET != 1 || nPOST != 1 {
		t.Fatalf("GETs=%d POSTs=%d", nGET, nPOST)
	}
}

func TestBatchUpdateUserDefinedMetadataContentAssociations_request(t *testing.T) {
	var gotPath string
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"collection_id":"col-1"}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	body := []byte(`{"collection_id":"col-1","data":[{"user_defined_metadata_field_id":"udm","metadata_field_name":"dept","metadata_field_value":"x","content_filter":{"content_id":"c1"}}]}`)
	_, err := c.BatchUpdateUserDefinedMetadataContentAssociations(context.Background(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	want := KnowledgeRESTPrefix + "/collections/col-1/user-defined-metadata-content-associations"
	if gotPath != want {
		t.Fatalf("path %q want %q", gotPath, want)
	}
	if got["collection_id"] != "col-1" {
		t.Fatalf("decoded body: %v", got)
	}
}

func TestSyncCollectionMetadataFields_request(t *testing.T) {
	var gotPath, gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"collectionId":"col-1"}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	_, err := c.SyncCollectionMetadataFields(context.Background(), "col-1", []byte(`{"collectionId":"col-1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method %s", gotMethod)
	}
	want := KnowledgeRESTPrefix + "/collections/col-1/user-defined-metadata-fields:syncMetadata"
	if gotPath != want {
		t.Fatalf("path %q want %q", gotPath, want)
	}
}

func TestStatusErrorOnHTTP400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"bad"}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	_, err := c.GetMetadataField(context.Background(), "x")
	se, ok := err.(*StatusError)
	if !ok || se.StatusCode != 400 {
		t.Fatalf("got %#v", err)
	}
}
