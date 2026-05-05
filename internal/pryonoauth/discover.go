package pryonoauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	extaccessorgv1a1 "bitbucket.org/pryoninc/api-schema/gen/pb-go/pryon/api/ext/access/org/v1alpha1"
	"google.golang.org/protobuf/encoding/protojson"
)

// DiscoverParams configures POST /api/access/v1alpha1/idp/discover.
type DiscoverParams struct {
	// BaseURL is the deployment root (e.g. https://auth.example.com) with no trailing slash.
	BaseURL string
	// EmailAddress is the user email or domain hint for discovery.
	EmailAddress string
	// OrgID, if non-empty, is sent as x-pryon-org-id.
	OrgID string

	HTTPClient *http.Client
	Insecure   bool
}

type errorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Discover calls the Pryon IdP discovery endpoint and returns the protobuf response.
func Discover(ctx context.Context, p DiscoverParams) (*extaccessorgv1a1.GetIdpDiscoveryResponse, error) {
	base := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("pryonoauth: BaseURL is required")
	}
	if strings.TrimSpace(p.EmailAddress) == "" {
		return nil, fmt.Errorf("pryonoauth: EmailAddress is required")
	}

	client := coalesceClient(p.HTTPClient, p.Insecure, 10*time.Second)

	body, err := protojson.Marshal(&extaccessorgv1a1.CreateIdpDiscoveryRequest{
		EmailAddress: p.EmailAddress,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+PathIDPDiscover, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.OrgID != "" {
		req.Header.Set(headerPryonOrgID, p.OrgID)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotAcceptable {
			return nil, fmt.Errorf("multiple identity providers found for email address; try specifying an org: %s", p.EmailAddress)
		}
		var er errorResponse
		if json.Unmarshal(raw, &er) == nil && er.Message != "" {
			return nil, fmt.Errorf("idp discover failed: %s: %s", resp.Status, er.Message)
		}
		return nil, fmt.Errorf("idp discover failed: %s", resp.Status)
	}

	var out extaccessorgv1a1.GetIdpDiscoveryResponse
	if err := protojson.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
