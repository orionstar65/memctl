package pryonoauth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTokenClientCredentials_OK(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if got := r.FormValue("grant_type"); got != "client_credentials" {
			t.Errorf("grant_type=%q", got)
		}
		cid, csec, basicOK := r.BasicAuth()
		if basicOK {
			if cid != "cid" || csec != "sec" {
				t.Errorf("basic auth client: id=%q secret=%q", cid, csec)
			}
		} else {
			if r.FormValue("client_id") != "cid" || r.FormValue("client_secret") != "sec" {
				t.Errorf("form client_id/secret: %q / %q", r.FormValue("client_id"), r.FormValue("client_secret"))
			}
		}
		if got := r.FormValue("audience"); got != AudiencePryonAPI {
			t.Errorf("audience=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "at1",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	t.Cleanup(ts.Close)

	tok, err := TokenClientCredentials(context.Background(), ClientCredentialsParams{
		TokenURL:     ts.URL,
		ClientID:     "cid",
		ClientSecret: "sec",
		HTTPClient:   ts.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "at1" {
		t.Fatalf("access_token %q", tok.AccessToken)
	}
	if tok.TokenType != "Bearer" {
		t.Fatalf("token_type %q", tok.TokenType)
	}
	if !tok.Expiry.After(time.Now()) {
		t.Fatal("expected non-zero expiry")
	}
}

func TestTokenClientCredentials_CustomAudience(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if got := r.FormValue("audience"); got != "https://other/api" {
			t.Errorf("audience=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "x", "token_type": "Bearer"})
	}))
	t.Cleanup(ts.Close)

	_, err := TokenClientCredentials(context.Background(), ClientCredentialsParams{
		TokenURL:     ts.URL,
		ClientID:     "cid",
		ClientSecret: "sec",
		Audience:     "https://other/api",
		HTTPClient:   ts.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestFetchAuthorizationServerMetadata_OK(t *testing.T) {
	t.Parallel()

	doc := `{"token_endpoint":"https://idp/t","authorization_endpoint":"https://idp/a","issuer":"https://idp"}`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		_, _ = io.Copy(w, strings.NewReader(doc))
	}))
	t.Cleanup(ts.Close)

	ep, err := FetchAuthorizationServerMetadata(context.Background(), ts.Client(), false, ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	if ep.TokenURL != "https://idp/t" || ep.AuthURL != "https://idp/a" {
		t.Fatalf("endpoints %+v", ep)
	}
}

func TestTokenResourceOwnerPassword_OK(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.FormValue("grant_type") != "password" {
			t.Errorf("grant_type=%q", r.FormValue("grant_type"))
		}
		if r.FormValue("username") != "u" || r.FormValue("password") != "p" {
			t.Errorf("credentials")
		}
		cid, _, basicOK := r.BasicAuth()
		if basicOK {
			if cid != "cid" {
				t.Errorf("basic client_id=%q", cid)
			}
		} else if r.FormValue("client_id") != "cid" {
			t.Errorf("form client_id=%q", r.FormValue("client_id"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok-pass",
			"token_type":   "Bearer",
			"expires_in":   60,
		})
	}))
	t.Cleanup(ts.Close)

	tok, err := TokenResourceOwnerPassword(context.Background(), ResourceOwnerPasswordParams{
		TokenURL:   ts.URL,
		AuthURL:    "https://idp/authorize",
		ClientID:   "cid",
		Username:   "u",
		Password:   "p",
		HTTPClient: ts.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "tok-pass" {
		t.Fatalf("got %q", tok.AccessToken)
	}
}

func TestTokenResourceOwnerPassword_WithoutAuthURL(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") != "password" {
			t.Errorf("grant_type=%q", r.FormValue("grant_type"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok2",
			"token_type":   "Bearer",
		})
	}))
	t.Cleanup(ts.Close)

	tok, err := TokenResourceOwnerPassword(context.Background(), ResourceOwnerPasswordParams{
		TokenURL:   ts.URL,
		ClientID:   "cid",
		Username:   "u",
		Password:   "p",
		HTTPClient: ts.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "tok2" {
		t.Fatalf("got %q", tok.AccessToken)
	}
}
