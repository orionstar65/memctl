package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bitbucket.org/pryoninc/memctl/pkg/config"
	"github.com/spf13/viper"
	"golang.org/x/oauth2"
)

func TestResolveAccessToken_FromViper(t *testing.T) {
	t.Cleanup(viper.Reset)
	viper.Set("token", "  jwt-here  ")
	tok, src, err := ResolveAccessToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tok != "jwt-here" {
		t.Fatalf("token: got %q", tok)
	}
	if src != "token" {
		t.Fatalf("source: got %q", src)
	}
}

func TestResolveAccessToken_Missing(t *testing.T) {
	t.Cleanup(viper.Reset)
	t.Setenv("HOME", t.TempDir())
	_, _, err := ResolveAccessToken(context.Background())
	if err == nil {
		t.Fatal("want error")
	}
	if !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("want ErrNotLoggedIn, got %v", err)
	}
}

func TestResolveAccessToken_FromCache(t *testing.T) {
	t.Cleanup(viper.Reset)
	home := t.TempDir()
	t.Setenv("HOME", home)
	cachePath := TokenCachePath()
	tok := &oauth2.Token{
		AccessToken: "from-cache",
		Expiry:      time.Now().Add(time.Hour),
	}
	if err := WriteCachedToken(cachePath, tok); err != nil {
		t.Fatal(err)
	}
	got, src, err := ResolveAccessToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != "from-cache" || src != "cache" {
		t.Fatalf("got %q %q", got, src)
	}
}

func TestResolveAccessToken_Refresh(t *testing.T) {
	t.Cleanup(viper.Reset)
	home := t.TempDir()
	t.Setenv("HOME", home)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.FormValue("grant_type") != "refresh_token" {
			t.Errorf("grant_type=%q", r.FormValue("grant_type"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "refreshed",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	t.Cleanup(ts.Close)

	viper.Set(config.KeyAuthTokenURL, ts.URL)
	viper.Set(config.KeyAuthClientID, "cid")
	viper.Set(config.KeyAuthClientSecret, "sec")

	cachePath := TokenCachePath()
	cached := &oauth2.Token{
		AccessToken:  "stale",
		RefreshToken: "refr",
		Expiry:       time.Now().Add(-time.Hour),
	}
	if err := WriteCachedToken(cachePath, cached); err != nil {
		t.Fatal(err)
	}

	got, src, err := ResolveAccessToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != "refreshed" || src != "cache" {
		t.Fatalf("got %q %q", got, src)
	}
	reRead, err := ReadCachedToken(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	if reRead.AccessToken != "refreshed" {
		t.Fatalf("cache not updated: %q", reRead.AccessToken)
	}
}
