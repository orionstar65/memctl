package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
	"golang.org/x/oauth2"
)

const refreshLead = 60 * time.Second

// TokenFile is persisted to ~/.config/memctl/token.json.
type TokenFile struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	TokenType    string    `json:"token_type,omitempty"`
	Expiry       time.Time `json:"expiry"`
}

// Store reads and writes token.json.
type Store struct {
	Path string
}

// DefaultTokenPath returns ~/.config/memctl/token.json.
func DefaultTokenPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "memctl", "token.json"), nil
}

// NewStore uses DefaultTokenPath.
func NewStore() (*Store, error) {
	p, err := DefaultTokenPath()
	if err != nil {
		return nil, err
	}
	return &Store{Path: p}, nil
}

// Load reads the token file; returns nil, nil if missing.
func (s *Store) Load() (*TokenFile, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var f TokenFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

// Save writes the token file with 0600 permissions.
func (s *Store) Save(f *TokenFile) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}

// Delete removes the token file.
func (s *Store) Delete() error {
	err := os.Remove(s.Path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ToOAuth2 converts to golang.org/x/oauth2.Token.
func (f *TokenFile) ToOAuth2() *oauth2.Token {
	if f == nil {
		return nil
	}
	return &oauth2.Token{
		AccessToken:  f.AccessToken,
		RefreshToken: f.RefreshToken,
		TokenType:    f.TokenType,
		Expiry:       f.Expiry,
	}
}

// FromOAuth2 builds a TokenFile from oauth2.Token.
func FromOAuth2(t *oauth2.Token) *TokenFile {
	if t == nil {
		return nil
	}
	return &TokenFile{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		TokenType:    t.TokenType,
		Expiry:       t.Expiry,
	}
}

// APIBaseURL returns the configured Pryon base URL (no trailing slash).
func APIBaseURL() string {
	if v := viper.GetString("api_url"); v != "" {
		return stringsTrimSlash(v)
	}
	return stringsTrimSlash(viper.GetString("api.url"))
}

// OrgID returns organization id for Access API headers.
func OrgID() string {
	if v := viper.GetString("org_id"); v != "" {
		return v
	}
	return viper.GetString("auth.org_id")
}

// ClientID returns OAuth client id.
func ClientID() string {
	if v := viper.GetString("auth.client_id"); v != "" {
		return v
	}
	return viper.GetString("auth_client_id")
}

func stringsTrimSlash(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), "/")
}

// ErrNotLoggedIn is returned when no token override or file exists.
var ErrNotLoggedIn = errors.New("not logged in: no token file and no MEMCTL_TOKEN/--token")

// ResolveAccessToken returns a bearer token: --token / MEMCTL_TOKEN first, else file (+ refresh).
func ResolveAccessToken(ctx context.Context, hc *http.Client) (accessToken string, source string, err error) {
	if hc == nil {
		hc = http.DefaultClient
	}
	if v := viper.GetString("token"); v != "" {
		return v, "flag", nil
	}
	if v := os.Getenv("MEMCTL_TOKEN"); v != "" {
		return v, "env", nil
	}
	store, err := NewStore()
	if err != nil {
		return "", "", err
	}
	file, err := store.Load()
	if err != nil {
		return "", "", err
	}
	if file == nil || file.AccessToken == "" {
		return "", "", ErrNotLoggedIn
	}
	base := APIBaseURL()
	if base == "" {
		return "", "", fmt.Errorf("api url is required to refresh token (set api.url or --api-url)")
	}
	cid := ClientID()
	if cid == "" {
		return "", "", fmt.Errorf("auth client id is required to refresh token (set auth.client_id or MEMCTL_AUTH_CLIENT_ID)")
	}
	tok := file.ToOAuth2()
	fresh, err := ensureFresh(ctx, base, OrgID(), cid, tok, store, hc)
	if err != nil {
		return "", "", err
	}
	return fresh.AccessToken, "file", nil
}

func ensureFresh(ctx context.Context, baseURL, orgID, clientID string, tok *oauth2.Token, store *Store, hc *http.Client) (*oauth2.Token, error) {
	if tok.RefreshToken == "" {
		return tok, nil
	}
	if !tok.Expiry.IsZero() && time.Until(tok.Expiry) > refreshLead {
		return tok, nil
	}
	meta, err := Discover(ctx, baseURL, orgID, hc)
	if err != nil {
		return nil, err
	}
	cfg := &oauth2.Config{
		ClientID: clientID,
		Endpoint: oauth2.Endpoint{
			TokenURL: meta.TokenEndpoint,
		},
	}
	newTok, err := cfg.TokenSource(ctx, tok).Token()
	if err != nil {
		return nil, fmt.Errorf("token refresh: %w", err)
	}
	if err := store.Save(FromOAuth2(newTok)); err != nil {
		return nil, fmt.Errorf("save refreshed token: %w", err)
	}
	return newTok, nil
}
