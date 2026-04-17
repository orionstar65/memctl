package metadata

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
)

// GetOrgMetadataField loads an org metadata field by UUID or db_field_name.
// Name resolution searches USER_DEFINED_METADATA fields first, then system metadata fields.
func GetOrgMetadataField(ctx context.Context, c *api.Client, ref string) (map[string]any, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, fmt.Errorf("empty field reference")
	}
	if api.IsLikelyUUID(ref) {
		return c.GetMetadataField(ctx, ref)
	}
	items, err := c.ListAllMetadataFields(ctx, OriginValues("user_defined"))
	if err != nil {
		return nil, err
	}
	if it, err := api.FindOrgMetadataFieldByDBFieldName(items, ref); err == nil {
		return it, nil
	}
	sys, err := c.ListAllSystemMetadataFields(ctx, nil)
	if err != nil {
		return nil, err
	}
	return api.FindOrgMetadataFieldByDBFieldName(sys, ref)
}

// ResolveOrgMetadataFieldID returns the org metadata_field_id for a UUID or db_field_name.
func ResolveOrgMetadataFieldID(ctx context.Context, c *api.Client, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", fmt.Errorf("empty field reference")
	}
	if api.IsLikelyUUID(ref) {
		return ref, nil
	}
	m, err := GetOrgMetadataField(ctx, c, ref)
	if err != nil {
		return "", err
	}
	id := api.MetadataFieldIDFromField(m)
	if id == "" {
		return "", fmt.Errorf("could not resolve metadata_field_id for %q", ref)
	}
	return id, nil
}

// OriginValues maps CLI --origin to Access API query parameters.
func OriginValues(originFlag string) url.Values {
	q := url.Values{}
	switch strings.ToLower(strings.TrimSpace(originFlag)) {
	case "user_defined", "":
		q.Set("origin", "USER_DEFINED_METADATA")
	case "user_selected":
		q.Set("origin", "USER_SELECTED_DATA_SOURCE")
	case "all":
		// omit origin filter
	case "system":
		// caller should use ListSystemMetadataFields instead
		return q
	default:
		q.Set("origin", "USER_DEFINED_METADATA")
	}
	return q
}

// ResolveCollectionID resolves a collection UUID or a unique display_name.
func ResolveCollectionID(ctx context.Context, c *api.Client, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", fmt.Errorf("empty collection reference")
	}
	if api.IsLikelyUUID(ref) {
		return ref, nil
	}
	cols, err := c.ListAllCollections(ctx)
	if err != nil {
		return "", err
	}
	var hits []string
	for _, col := range cols {
		d := api.UnwrapData(col)
		if api.StringField(d, "display_name", "displayName") != ref {
			continue
		}
		id := api.StringField(d, "collection_id", "collectionId", "kd_succession_id")
		if id != "" {
			hits = append(hits, id)
		}
	}
	switch len(hits) {
	case 0:
		return "", fmt.Errorf("no collection with display_name %q", ref)
	case 1:
		return hits[0], nil
	default:
		return "", fmt.Errorf("ambiguous collection display_name %q (%d matches); use the collection UUID", ref, len(hits))
	}
}

// ResolveCollectionUDMField loads org + collection UDM fields and resolves fieldRef.
func ResolveCollectionUDMField(ctx context.Context, c *api.Client, collectionID, fieldRef string) (map[string]any, error) {
	orgFields, err := c.ListAllMetadataFields(ctx, OriginValues("user_defined"))
	if err != nil {
		return nil, err
	}
	udmItems, err := c.ListAllUserDefinedMetadataFields(ctx, collectionID, nil)
	if err != nil {
		return nil, err
	}
	return api.FindCollectionUDMField(orgFields, udmItems, fieldRef)
}
