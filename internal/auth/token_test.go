package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/spf13/viper"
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
	_, _, err := ResolveAccessToken(context.Background())
	if err == nil {
		t.Fatal("want error")
	}
	if !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("want ErrNotLoggedIn, got %v", err)
	}
}
