package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
)

// ApplyManifestOptions controls manifest application.
type ApplyManifestOptions struct {
	DryRun bool
	Prune  bool
}

// ApplyManifest reconciles live state toward the manifest.
func ApplyManifest(ctx context.Context, c *api.Client, m *MetadataManifest, o ApplyManifestOptions) error {
	orgByName := map[string]ManifestOrgField{}
	for _, f := range m.Org.Fields {
		orgByName[f.Name] = f
	}

	if !o.DryRun {
		for _, of := range m.Org.Fields {
			if err := ensureOrgField(ctx, c, of); err != nil {
				return err
			}
		}
	}

	for _, col := range m.Collections {
		ref := strings.TrimSpace(col.ID)
		if ref == "" {
			ref = col.Name
		}
		collectionID, err := ResolveCollectionID(ctx, c, ref)
		if err != nil {
			return err
		}

		for _, cf := range col.Fields {
			of, ok := orgByName[cf.Ref]
			if !ok {
				return fmt.Errorf("unknown org field ref %q", cf.Ref)
			}
			if !o.DryRun {
				if err := ensureCollectionField(ctx, c, collectionID, cf, of); err != nil {
					return err
				}
			}
			metaID, err := ResolveOrgMetadataFieldID(ctx, c, of.Name)
			if err != nil {
				return err
			}
			udm, err := ResolveCollectionUDMField(ctx, c, collectionID, of.Name)
			if err != nil {
				return err
			}
			udmID := api.StringField(api.UDMFieldDataFromItem(udm), "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
			org, err := c.GetMetadataField(ctx, metaID)
			if err != nil {
				return err
			}
			od := api.MetadataFieldDataFromItem(org)
			dt := NormalizeDataType(od["data_type"])
			isArray := false
			if b, ok := od["is_array"].(bool); ok {
				isArray = b
			}
			if o.DryRun {
				continue
			}
			for _, raw := range cf.Values {
				valStrs, disp := splitManifestValue(raw)
				for _, vs := range valStrs {
					parsed, err := ParseValuesForField(dt, isArray, []string{vs})
					if err != nil {
						return err
					}
					body := map[string]any{
						"data": map[string]any{
							"collection_id":                  collectionID,
							"user_defined_metadata_field_id": udmID,
							"value":                          parsed,
							"value_display_name":             disp,
						},
					}
					b, err := json.Marshal(body)
					if err != nil {
						return err
					}
					if _, err := c.CreateUserDefinedMetadataFieldValue(ctx, b); err != nil {
						_ = udmID // value may already exist
					}
				}
			}
		}

		for ti, te := range col.Tags {
			if o.DryRun {
				continue
			}
			rows, err := ExpandTaggingEntry(ctx, c, collectionID, ti, te)
			if err != nil {
				return err
			}
			for i := 0; i < len(rows); i += 50 {
				j := i + 50
				if j > len(rows) {
					j = len(rows)
				}
				part := rows[i:j]
				body := map[string]any{"collection_id": collectionID, "data": part}
				b, err := json.Marshal(body)
				if err != nil {
					return err
				}
				if _, err := c.BatchUpdateUserDefinedMetadataContentAssociations(ctx, b); err != nil {
					return err
				}
			}
		}
	}

	for _, s := range m.Sync {
		if o.DryRun {
			continue
		}
		cid, err := ResolveCollectionID(ctx, c, s.Collection)
		if err != nil {
			return err
		}
		syncBody := []byte(fmt.Sprintf(`{"collectionId":%q}`, cid))
		if s.Metadata {
			if _, err := c.SyncCollectionMetadataFields(ctx, cid, syncBody); err != nil {
				return err
			}
		}
		if s.QueryExtraction {
			if _, err := c.SyncCollectionMetadataQueryExtraction(ctx, cid, syncBody); err != nil {
				return err
			}
		}
	}
	return nil
}

func ensureOrgField(ctx context.Context, c *api.Client, of ManifestOrgField) error {
	items, err := c.ListAllMetadataFields(ctx, OriginValues("user_defined"))
	if err != nil {
		return err
	}
	if _, err := api.FindOrgMetadataFieldByDBFieldName(items, of.Name); err == nil {
		return nil
	}
	dt, err := dataTypeFromManifestType(of.Type)
	if err != nil {
		return err
	}
	body := map[string]any{
		"data": map[string]any{
			"db_field_name":      of.Name,
			"display_field_name": of.DisplayName,
			"data_type":          dt,
			"origin":             "USER_DEFINED_METADATA",
			"is_array":           of.Array,
		},
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	_, err = c.CreateMetadataField(ctx, b)
	return err
}

func dataTypeFromManifestType(t string) (string, error) {
	return dataTypeFromManifestString(strings.ToLower(strings.TrimSpace(t)))
}

func dataTypeFromManifestString(s string) (string, error) {
	switch s {
	case "string":
		return "STRING", nil
	case "boolean":
		return "BOOLEAN", nil
	case "integer":
		return "INTEGER", nil
	case "decimal":
		return "DECIMAL", nil
	case "datetime":
		return "DATETIME", nil
	case "datetime-epoch":
		return "DATETIME_EPOCH", nil
	default:
		return "", fmt.Errorf("unknown manifest field type %q", s)
	}
}

func ensureCollectionField(ctx context.Context, c *api.Client, collectionID string, cf ManifestCollectionField, of ManifestOrgField) error {
	if _, err := ResolveCollectionUDMField(ctx, c, collectionID, of.Name); err == nil {
		return nil
	}
	metaID, err := ResolveOrgMetadataFieldID(ctx, c, of.Name)
	if err != nil {
		return err
	}
	display := cf.DisplayName
	if display == "" {
		display = of.DisplayName
	}
	description := strings.TrimSpace(cf.Description)
	if description == "" {
		description = display
	}
	body := map[string]any{
		"data": map[string]any{
			"collection_id":      collectionID,
			"metadata_field_id":  metaID,
			"display_field_name": display,
			"description":        description,
		},
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	_, err = c.CreateUserDefinedMetadataField(ctx, b)
	return err
}

func splitManifestValue(v any) ([]string, string) {
	switch t := v.(type) {
	case string:
		return []string{t}, ""
	case map[string]any:
		vs := fmt.Sprint(t["value"])
		dn := ""
		if s, ok := t["displayName"].(string); ok {
			dn = s
		}
		return []string{vs}, dn
	default:
		return []string{fmt.Sprint(t)}, ""
	}
}
