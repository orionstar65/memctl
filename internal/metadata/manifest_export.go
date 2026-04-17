package metadata

import (
	"context"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
	"gopkg.in/yaml.v3"
)

// ExportCollectionManifest returns a YAML manifest skeleton for a collection.
func ExportCollectionManifest(ctx context.Context, c *api.Client, collectionRef string) (string, error) {
	collectionID, err := ResolveCollectionID(ctx, c, collectionRef)
	if err != nil {
		return "", err
	}
	fields, err := c.ListAllUserDefinedMetadataFields(ctx, collectionID, nil)
	if err != nil {
		return "", err
	}

	var orgFields []ManifestOrgField
	seen := map[string]struct{}{}
	var colFields []ManifestCollectionField
	for _, f := range fields {
		d := api.UDMFieldDataFromItem(f)
		mfid := api.StringField(d, "metadata_field_id", "metadataFieldId")
		if mfid == "" {
			continue
		}
		org, err := c.GetMetadataField(ctx, mfid)
		if err != nil {
			return "", err
		}
		od := api.MetadataFieldDataFromItem(org)
		name := api.StringField(od, "db_field_name", "dbFieldName")
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		dt := NormalizeDataType(od["data_type"])
		typeStr := strings.ToLower(strings.TrimPrefix(dt, "DATATYPE_"))
		if typeStr == "unspecified" || typeStr == "" {
			typeStr = "string"
		}
		orgFields = append(orgFields, ManifestOrgField{
			Name:        name,
			DisplayName: api.StringField(od, "display_field_name", "displayFieldName"),
			Type:        typeStr,
			Array:       od["is_array"] == true,
		})
		udmID := api.StringField(d, "user_defined_metadata_field_id", "userDefinedMetadataFieldId")
		vals, err := c.ListAllUserDefinedMetadataFieldValues(ctx, collectionID, udmID, nil)
		if err != nil {
			return "", err
		}
		var vany []any
		for _, v := range vals {
			vd := api.UDMValueDataFromItem(v)
			vany = append(vany, vd["value"])
		}
		colFields = append(colFields, ManifestCollectionField{
			Ref:         name,
			DisplayName: api.StringField(d, "display_field_name", "displayFieldName"),
			Description: api.StringField(d, "description"),
			Values:      vany,
		})
	}

	m := MetadataManifest{
		APIVersion: "memctl/v1",
		Kind:       "MetadataManifest",
	}
	m.Org.Fields = orgFields
	m.Collections = []ManifestCollection{{
		ID:     collectionID,
		Fields: colFields,
	}}

	b, err := yaml.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
