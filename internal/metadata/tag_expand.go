package metadata

import (
	"context"
	"fmt"
	"os"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"github.com/spf13/viper"
)

// URLTarget is a resolved content reference for tagging.
type URLTarget struct {
	ID  string
	Loc string
}

// ExpandTaggingEntry builds batch association rows for a TagEntry.
func ExpandTaggingEntry(ctx context.Context, client *api.Client, collectionID string, ei int, e TagEntry) ([]map[string]any, error) {
	udm, err := ResolveCollectionUDMField(ctx, client, collectionID, e.Field)
	if err != nil {
		return nil, fmt.Errorf("entries[%d] field %q: %w", ei, e.Field, err)
	}
	ud := api.UDMFieldDataFromItem(udm)
	udmID := api.StringField(ud, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
	metaFieldID := api.StringField(ud, "metadata_field_id", "metadataFieldId")
	org, err := client.GetMetadataField(ctx, metaFieldID)
	if err != nil {
		return nil, err
	}
	od := api.MetadataFieldDataFromItem(org)
	dbName := api.StringField(od, "db_field_name", "dbFieldName")
	dt := NormalizeDataType(od["data_type"])
	isArray := false
	if b, ok := od["is_array"].(bool); ok {
		isArray = b
	}

	parsed, err := ParseValuesForField(dt, isArray, e.Values)
	// Org fields created before a manifest switch to datetime-epoch may still be DATETIME.
	// Tag values are then Unix seconds; accept them as DATETIME_EPOCH when DATETIME (RFC3339) fails.
	if err != nil && NormalizeDataType(dt) == "DATETIME" {
		if parsed2, err2 := ParseValuesForField("DATETIME_EPOCH", isArray, e.Values); err2 == nil {
			parsed = parsed2
			err = nil
		}
	}
	if err != nil {
		return nil, fmt.Errorf("entries[%d]: %w", ei, err)
	}
	valStrs := ParsedToValueStrings(parsed, isArray)

	var out []map[string]any
	for _, vs := range valStrs {
		for _, id := range e.Content.IDs {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			out = append(out, AssocRow(udmID, dbName, vs, id, ""))
		}
		for _, rawu := range e.Content.URLs {
			rawu = strings.TrimSpace(rawu)
			if rawu == "" {
				continue
			}
			r, err := ResolveURLTarget(ctx, client, collectionID, ei, rawu)
			if err != nil {
				return nil, err
			}
			out = append(out, AssocRow(udmID, dbName, vs, r.ID, r.Loc))
		}
	}
	return out, nil
}

// ResolveURLTarget resolves a URL to content id or source_location fallback.
func ResolveURLTarget(ctx context.Context, client *api.Client, collectionID string, ei int, rawu string) (URLTarget, error) {
	cid, amb, err := ResolveContentURL(ctx, client, collectionID, rawu)
	if len(amb) > 0 {
		return URLTarget{}, fmt.Errorf("entries[%d] url %q: ambiguous matches %v", ei, rawu, amb)
	}
	if err != nil {
		return URLTarget{}, err
	}
	policy := strings.ToLower(strings.TrimSpace(viper.GetString("metadata.url_ambiguity_policy")))
	if policy == "" {
		policy = "fallback"
	}
	if cid != "" {
		return URLTarget{ID: cid}, nil
	}
	if policy == "strict" {
		return URLTarget{}, fmt.Errorf("entries[%d] url %q: no match (set metadata.url_ambiguity_policy=fallback)", ei, rawu)
	}
	fmt.Fprintf(os.Stderr, "warning: no local match for URL %q; submitting content_source_location\n", rawu)
	return URLTarget{Loc: rawu}, nil
}

// AssocRow builds one UserDefinedMetadataContentAssociation map.
func AssocRow(udmID, dbName, value, contentID, sourceURL string) map[string]any {
	row := map[string]any{
		"user_defined_metadata_field_id": udmID,
		"metadata_field_name":            dbName,
		"metadata_field_value":           value,
	}
	if sourceURL != "" {
		row["content_filter"] = map[string]any{"content_source_location": sourceURL}
	} else {
		row["content_filter"] = map[string]any{"content_id": contentID}
	}
	return row
}

// ParsedToValueStrings flattens ParseValuesForField output to strings for association rows.
func ParsedToValueStrings(parsed any, isArray bool) []string {
	if isArray {
		arr, ok := parsed.([]any)
		if !ok {
			return []string{fmt.Sprintf("%v", parsed)}
		}
		var out []string
		for _, el := range arr {
			out = append(out, fmt.Sprintf("%v", el))
		}
		return out
	}
	return []string{fmt.Sprintf("%v", parsed)}
}
