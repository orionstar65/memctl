package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bitbucket.org/pryoninc/memctl/internal/pryonoauth"
	"bitbucket.org/pryoninc/memctl/pkg/config"
	"github.com/spf13/viper"
	"golang.org/x/oauth2"
)

const tokenFileName = "token.json"

// tokenRefreshSkew refreshes access tokens this long before OAuth expiry when possible.
const tokenRefreshSkew = 90 * time.Second

// TokenCachePath returns ~/.config/memctl/token.json.
func TokenCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".config", "memctl", tokenFileName)
	}
	return filepath.Join(home, ".config", "memctl", tokenFileName)
}

// ReadCachedToken reads and unmarshals the OAuth token file. Returns nil, nil if the file is missing.
func ReadCachedToken(path string) (*oauth2.Token, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var tok oauth2.Token
	if err := json.Unmarshal(b, &tok); err != nil {
		return nil, fmt.Errorf("parse token cache: %w", err)
	}
	return &tok, nil
}

// WriteCachedToken writes the token as JSON with mode 0600.
func WriteCachedToken(path string, tok *oauth2.Token) error {
	if tok == nil {
		return errors.New("token is nil")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// RemoveCachedToken deletes the token cache file if present.
func RemoveCachedToken(path string) error {
	err := os.Remove(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func cachedAccessValid(tok *oauth2.Token) bool {
	if tok == nil || tok.AccessToken == "" {
		return false
	}
	if tok.Expiry.IsZero() {
		return true
	}
	return time.Until(tok.Expiry) > tokenRefreshSkew
}

func refreshCachedToken(ctx context.Context, cached *oauth2.Token) (*oauth2.Token, error) {
	tokenURL := strings.TrimSpace(viper.GetString(config.KeyAuthTokenURL))
	if tokenURL == "" {
		return nil, fmt.Errorf("cannot refresh: %s is not set", config.KeyAuthTokenURL)
	}
	insecure := viper.GetBool(config.KeyAuthInsecure)
	cfg := &oauth2.Config{
		ClientID:     strings.TrimSpace(viper.GetString(config.KeyAuthClientID)),
		ClientSecret: strings.TrimSpace(viper.GetString(config.KeyAuthClientSecret)),
		Endpoint: oauth2.Endpoint{
			TokenURL: tokenURL,
		},
	}
	reqCtx := ctx
	if hc := pryonoauth.OAuthHTTPClient(insecure); hc != nil {
		reqCtx = context.WithValue(ctx, oauth2.HTTPClient, hc)
	}
	src := cfg.TokenSource(reqCtx, cached)
	return src.Token()
}
