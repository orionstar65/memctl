// Package pryonoauth implements Pryon Access OAuth helpers (IdP discovery, OIDC metadata,
// client credentials, resource-owner password, and browser PKCE) for memctl and other callers.
package pryonoauth

import (
	"crypto/tls"
	"net/http"
	"time"
)

const (
	// PathIDPDiscover is the Access API path for IdP discovery (POST).
	PathIDPDiscover = "/api/access/v1alpha1/idp/discover"
	// AudiencePryonAPI is the default OAuth audience for Pryon APIs (matches auth10cli).
	AudiencePryonAPI = "https://pryon/api"
	headerPryonOrgID = "x-pryon-org-id"
)

func httpClient(insecure bool, timeout time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if insecure {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // explicit operator opt-in
	}
	return &http.Client{Transport: tr, Timeout: timeout}
}

func coalesceClient(c *http.Client, insecure bool, timeout time.Duration) *http.Client {
	if c != nil {
		return c
	}
	return httpClient(insecure, timeout)
}
