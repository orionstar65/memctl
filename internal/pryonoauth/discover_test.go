package pryonoauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	extaccessorgv1a1 "bitbucket.org/pryoninc/api-schema/gen/pb-go/pryon/api/ext/access/org/v1alpha1"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestDiscover_OK(t *testing.T) {
	t.Parallel()

	want := &extaccessorgv1a1.GetIdpDiscoveryResponse{
		Data: &extaccessorgv1a1.OIDCInfo{
			DiscoveryUri: "https://idp.example/.well-known/openid-configuration",
		},
	}
	raw, err := protojson.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != PathIDPDiscover {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get(headerPryonOrgID) != "org-1" {
			t.Errorf("org header: got %q", r.Header.Get(headerPryonOrgID))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	t.Cleanup(ts.Close)

	root := ts.URL
	got, err := Discover(context.Background(), DiscoverParams{
		BaseURL:      root,
		EmailAddress: "user@example.com",
		OrgID:        "org-1",
		HTTPClient:   ts.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetData().GetDiscoveryUri() != want.GetData().GetDiscoveryUri() {
		t.Fatalf("discovery_uri: got %q want %q", got.GetData().GetDiscoveryUri(), want.GetData().GetDiscoveryUri())
	}
}

func TestDiscover_NotAcceptable(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotAcceptable)
	}))
	t.Cleanup(ts.Close)

	_, err := Discover(context.Background(), DiscoverParams{
		BaseURL:      ts.URL,
		EmailAddress: "user@example.com",
		HTTPClient:   ts.Client(),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
