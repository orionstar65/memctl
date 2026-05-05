package pryonoauth

import (
	"fmt"
	"net/url"
	"strings"
)

// LocalhostRedirectForPKCE parses redirectURI from IdP OIDC metadata (e.g. OIDCInfo.redirect_uri)
// into PKCE callback listen address and path. Empty redirectURI returns defaults ":8080" and "/callback".
func LocalhostRedirectForPKCE(redirectURI string) (callbackListenAddr, callbackPath string, err error) {
	if strings.TrimSpace(redirectURI) == "" {
		return defaultPKCECallbackAddr, defaultPKCECallbackPath, nil
	}
	u, err := url.Parse(redirectURI)
	if err != nil {
		return "", "", err
	}
	if u.Scheme != "http" {
		return "", "", fmt.Errorf("redirect_uri must use http scheme for local callback: %q", redirectURI)
	}
	host := strings.ToLower(u.Hostname())
	if host != "localhost" && host != "127.0.0.1" {
		return "", "", fmt.Errorf("redirect_uri host must be localhost or 127.0.0.1: %q", redirectURI)
	}
	port := u.Port()
	if port == "" {
		port = "80"
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	return ":" + port, path, nil
}
