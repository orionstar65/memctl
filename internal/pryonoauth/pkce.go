package pryonoauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const (
	defaultPKCECallbackPath = "/callback"
	defaultPKCECallbackAddr = ":8080"
	defaultPKCETimeout      = 10 * time.Minute
	defaultPKCEShutdownWait = 5 * time.Second
	pkceStateBytes          = 32
)

// PKCEParams configures the OAuth2 authorization-code flow with PKCE and a localhost callback.
type PKCEParams struct {
	TokenURL string
	AuthURL  string
	ClientID string

	// OpenURL opens the authorization URL in a browser (required).
	OpenURL func(url string) error

	// CallbackListenAddr is the listen address for the temporary HTTP server (default ":8080").
	CallbackListenAddr string
	// CallbackPath is the path for the redirect handler (default "/callback").
	CallbackPath string

	HTTPClient *http.Client
	Insecure   bool
	// Audience is sent on the authorize and token steps (default https://pryon/api when empty).
	Audience string
}

// TokenAuthorizationCodePKCE runs the browser PKCE flow and returns the full oauth2.Token.
// Redirect URL is http://localhost<CallbackListenAddr><CallbackPath> when CallbackListenAddr starts with ":";
// otherwise CallbackListenAddr is used as full host:port.
func TokenAuthorizationCodePKCE(ctx context.Context, p PKCEParams) (*oauth2.Token, error) {
	if p.TokenURL == "" || p.AuthURL == "" || p.ClientID == "" {
		return nil, fmt.Errorf("pryonoauth: TokenURL, AuthURL, and ClientID are required")
	}
	if p.OpenURL == nil {
		return nil, fmt.Errorf("pryonoauth: OpenURL is required")
	}
	aud := effectiveAudience(p.Audience)
	addr := p.CallbackListenAddr
	if addr == "" {
		addr = defaultPKCECallbackAddr
	}
	path := p.CallbackPath
	if path == "" {
		path = defaultPKCECallbackPath
	}
	redirectURL := "http://localhost" + addr + path
	if !startsWithColon(addr) {
		redirectURL = "http://" + addr + path
	}

	cfg := &oauth2.Config{
		ClientID:    p.ClientID,
		RedirectURL: redirectURL,
		Endpoint: oauth2.Endpoint{
			TokenURL: p.TokenURL,
			AuthURL:  p.AuthURL,
		},
	}

	stateBytes := make([]byte, pkceStateBytes)
	if _, err := rand.Read(stateBytes); err != nil {
		return nil, fmt.Errorf("generate oauth state: %w", err)
	}
	state := base64.URLEncoding.EncodeToString(stateBytes)
	verifier := oauth2.GenerateVerifier()
	authURL := cfg.AuthCodeURL(state,
		oauth2.AccessTypeOffline,
		oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("audience", aud),
	)

	resultCh := make(chan pkceCallbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc(path, pkceCallbackHandler(state, resultCh))

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	srvErr := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			srvErr <- fmt.Errorf("pkce callback server: %w", err)
		}
	}()

	if err := p.OpenURL(authURL); err != nil {
		_ = shutdownServer(context.Background(), server)
		return nil, fmt.Errorf("open browser: %w", err)
	}

	var result pkceCallbackResult
	select {
	case result = <-resultCh:
	case err := <-srvErr:
		return nil, err
	case <-time.After(defaultPKCETimeout):
		_ = shutdownServer(context.Background(), server)
		return nil, fmt.Errorf("timed out waiting for authorization (limit %v)", defaultPKCETimeout)
	case <-ctx.Done():
		_ = shutdownServer(context.Background(), server)
		return nil, ctx.Err()
	}

	_ = shutdownServer(context.Background(), server)

	if result.err != nil {
		return nil, result.err
	}

	exchangeOpts := []oauth2.AuthCodeOption{
		oauth2.VerifierOption(verifier),
		oauth2.SetAuthURLParam("audience", aud),
	}
	exchangeCtx := ctx
	var hc *http.Client
	if p.Insecure {
		hc = httpClient(true, 0)
	} else if p.HTTPClient != nil {
		hc = p.HTTPClient
	}
	if hc != nil {
		exchangeCtx = context.WithValue(ctx, oauth2.HTTPClient, hc)
	}
	return cfg.Exchange(exchangeCtx, result.code, exchangeOpts...)
}

type pkceCallbackResult struct {
	code string
	err  error
}

func pkceCallbackHandler(state string, out chan<- pkceCallbackResult) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			out <- pkceCallbackResult{err: fmt.Errorf("invalid state parameter")}
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}
		if errParam := r.URL.Query().Get("error"); errParam != "" {
			desc := r.URL.Query().Get("error_description")
			if desc == "" {
				desc = errParam
			}
			out <- pkceCallbackResult{err: fmt.Errorf("authorization failed: %s", desc)}
			http.Error(w, "authorization failed", http.StatusBadRequest)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			out <- pkceCallbackResult{err: fmt.Errorf("no authorization code in callback")}
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		}
		out <- pkceCallbackResult{code: code}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Authorization successful! You can close this window."))
	}
}

func shutdownServer(ctx context.Context, s *http.Server) error {
	c, cancel := context.WithTimeout(ctx, defaultPKCEShutdownWait)
	defer cancel()
	return s.Shutdown(c)
}

func startsWithColon(s string) bool {
	return len(s) > 0 && s[0] == ':'
}
