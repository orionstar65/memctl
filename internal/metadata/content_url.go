package metadata

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
)

// ResolveContentURL resolves a source_location-style URL to a content_id by scanning
// all content in the collection's active domain. Returns ambiguous IDs if multiple matches.
func ResolveContentURL(ctx context.Context, c *api.Client, collectionID, raw string) (contentID string, ambiguous []string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil, fmt.Errorf("empty URL")
	}
	dom, err := c.GetCollectionActiveDomain(ctx, collectionID)
	if err != nil {
		return "", nil, err
	}
	domainID, err := api.DomainIDFromCollectionDomain(dom)
	if err != nil {
		return "", nil, err
	}
	groups, err := c.ListAllContentGroups(ctx, domainID)
	if err != nil {
		return "", nil, err
	}
	want := NormalizeSourceURL(raw)
	var hits []string
	for _, g := range groups {
		gd := api.UnwrapData(g)
		cgid := api.StringField(gd, "content_group_id", "contentGroupId")
		if cgid == "" {
			continue
		}
		contents, err := c.ListAllContents(ctx, cgid)
		if err != nil {
			return "", nil, err
		}
		for _, item := range contents {
			cd := api.UnwrapData(item)
			loc := api.StringField(cd, "source_location", "sourceLocation")
			if loc == "" {
				continue
			}
			if MatchSourceLocation(want, loc) {
				id := api.StringField(cd, "content_id", "contentId")
				if id != "" {
					hits = append(hits, id)
				}
			}
		}
	}
	switch len(hits) {
	case 0:
		return "", nil, nil
	case 1:
		return hits[0], nil, nil
	default:
		return "", hits, fmt.Errorf("ambiguous URL")
	}
}

// NormalizeSourceURL trims, strips a trailing slash, and lower-cases the scheme/host for comparison.
func NormalizeSourceURL(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, "/")
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return s
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String()
}

// MatchSourceLocation compares two URLs with normalization and trailing-slash tolerance.
func MatchSourceLocation(a, b string) bool {
	return NormalizeSourceURL(a) == NormalizeSourceURL(b)
}
