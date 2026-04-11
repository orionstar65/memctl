package auth

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")
	s := &Store{Path: path}

	tf := &TokenFile{
		AccessToken:  "a",
		RefreshToken: "r",
		TokenType:    "Bearer",
		Expiry:       time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC),
	}
	if err := s.Save(tf); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o777 != 0o600 {
		t.Fatalf("want mode 0600, got %v", st.Mode())
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.AccessToken != tf.AccessToken || loaded.RefreshToken != tf.RefreshToken {
		t.Fatalf("mismatch: %+v vs %+v", loaded, tf)
	}
}

func TestFromOAuth2RoundTrip(t *testing.T) {
	tok := &oauth2.Token{
		AccessToken:  "x",
		RefreshToken: "y",
		TokenType:    "Bearer",
		Expiry:       time.Now().UTC().Truncate(time.Second),
	}
	f := FromOAuth2(tok)
	back := f.ToOAuth2()
	if back.AccessToken != tok.AccessToken || back.RefreshToken != tok.RefreshToken {
		t.Fatalf("round trip failed")
	}
}
