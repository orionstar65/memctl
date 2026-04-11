package connector

import (
	"net/url"
	"strings"
)

// ServiceTypeDisplay is a coarse label used for matching org services (mirrors admin UI naming).
type ServiceTypeDisplay string

const (
	Webpage    ServiceTypeDisplay = "WEBPAGE"
	S3         ServiceTypeDisplay = "S3"
	SharePoint ServiceTypeDisplay = "SHAREPOINT"
	GCS        ServiceTypeDisplay = "GCS"
	AzureBlob  ServiceTypeDisplay = "AZURE_BLOB"
	Unknown    ServiceTypeDisplay = "UNKNOWN"
)

// DetectServiceType returns a display type for URL heuristics (best-effort).
func DetectServiceType(sourceURL string) ServiceTypeDisplay {
	u, err := url.Parse(sourceURL)
	if err != nil || u.Hostname() == "" {
		return Unknown
	}
	host := strings.ToLower(u.Hostname())
	path := strings.ToLower(u.Path)

	switch {
	case strings.HasPrefix(sourceURL, "s3://"):
		return S3
	case strings.HasPrefix(sourceURL, "gs://"):
		return GCS
	case strings.Contains(host, "blob.core.windows.net"):
		return AzureBlob
	case strings.Contains(host, "sharepoint.com"), strings.Contains(host, "sharepoint.us"):
		return SharePoint
	case strings.Contains(host, "amazonaws.com") && strings.Contains(path, "s3"):
		return S3
	default:
		if strings.HasPrefix(u.Scheme, "http") {
			return Webpage
		}
		return Unknown
	}
}
