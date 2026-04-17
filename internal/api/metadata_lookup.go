package api

import (
	"fmt"
	"strings"
)

// FindOrgMetadataFieldByDBFieldName returns the list item whose org field db_field_name matches (case-sensitive).
// items are ListAllMetadataFields elements (GetMetadataFieldResponse-shaped).
func FindOrgMetadataFieldByDBFieldName(items []map[string]any, dbFieldName string) (map[string]any, error) {
	if dbFieldName == "" {
		return nil, fmt.Errorf("empty db_field_name")
	}
	var found map[string]any
	for _, it := range items {
		d := MetadataFieldDataFromItem(it)
		if StringField(d, "db_field_name", "dbFieldName") == dbFieldName {
			if found != nil {
				return nil, fmt.Errorf("ambiguous db_field_name %q", dbFieldName)
			}
			found = it
		}
	}
	if found == nil {
		return nil, fmt.Errorf("no org metadata field with db_field_name %q", dbFieldName)
	}
	return found, nil
}

// FindOrgMetadataFieldByID finds a list item by metadata_field_id.
func FindOrgMetadataFieldByID(items []map[string]any, metadataFieldID string) (map[string]any, error) {
	if metadataFieldID == "" {
		return nil, fmt.Errorf("empty metadata_field_id")
	}
	for _, it := range items {
		d := MetadataFieldDataFromItem(it)
		if StringField(d, "metadata_field_id", "metadataFieldId") == metadataFieldID {
			return it, nil
		}
	}
	return nil, fmt.Errorf("no org metadata field with id %q", metadataFieldID)
}

// FindCollectionUDMField resolves fieldRef as user_defined_metadata_field_id, metadata_field_id, or org db_field_name.
// orgFields should be the full org field list (for db_field_name → metadata_field_id); udmItems from ListAllUserDefinedMetadataFields.
func FindCollectionUDMField(orgFields []map[string]any, udmItems []map[string]any, fieldRef string) (map[string]any, error) {
	fieldRef = strings.TrimSpace(fieldRef)
	if fieldRef == "" {
		return nil, fmt.Errorf("empty field reference")
	}
	// UUID-like: try UDM id first, then org metadata_field_id.
	if IsLikelyUUID(fieldRef) {
		for _, it := range udmItems {
			d := UDMFieldDataFromItem(it)
			if StringField(d, "user_defined_metadata_field_id", "userDefinedMetadataFieldId") == fieldRef {
				return it, nil
			}
		}
		for _, it := range udmItems {
			d := UDMFieldDataFromItem(it)
			if StringField(d, "metadata_field_id", "metadataFieldId") == fieldRef {
				return it, nil
			}
		}
		return nil, fmt.Errorf("no collection metadata field matching id %q", fieldRef)
	}
	org, err := FindOrgMetadataFieldByDBFieldName(orgFields, fieldRef)
	if err != nil {
		return nil, err
	}
	orgID := MetadataFieldIDFromField(org)
	for _, it := range udmItems {
		d := UDMFieldDataFromItem(it)
		if StringField(d, "metadata_field_id", "metadataFieldId") == orgID {
			return it, nil
		}
	}
	return nil, fmt.Errorf("no subscribed collection field for org field %q", fieldRef)
}

// FindFieldValueByCanonicalString finds a value whose canonical value matches (string compare on JSON value).
func FindFieldValueByCanonicalString(items []map[string]any, canonical string) (map[string]any, error) {
	var hits []map[string]any
	for _, it := range items {
		d := UDMValueDataFromItem(it)
		if CanonicalValueString(d) == canonical {
			hits = append(hits, it)
		}
	}
	switch len(hits) {
	case 0:
		return nil, fmt.Errorf("no value matching canonical %q", canonical)
	case 1:
		return hits[0], nil
	default:
		return nil, fmt.Errorf("ambiguous canonical value %q (%d matches); use value id", canonical, len(hits))
	}
}

// CanonicalValueString returns a stable string form of the protobuf JSON value for comparisons.
func CanonicalValueString(data map[string]any) string {
	if data == nil {
		return ""
	}
	v, ok := data["value"]
	if !ok {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		// JSON numbers
		return fmt.Sprintf("%g", t)
	case bool:
		return fmt.Sprintf("%t", t)
	case map[string]any:
		// google.protobuf.Value object form
		if s, ok := t["stringValue"].(string); ok {
			return s
		}
		if b, ok := t["boolValue"].(bool); ok {
			return fmt.Sprintf("%t", b)
		}
		if n, ok := t["numberValue"].(float64); ok {
			return fmt.Sprintf("%g", n)
		}
		return ""
	default:
		return fmt.Sprintf("%v", t)
	}
}

// IsLikelyUUID reports whether s looks like a lowercase RFC-4122 UUID string.
func IsLikelyUUID(s string) bool {
	// Minimal check: hex + hyphens, length 36
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' {
			continue
		}
		return false
	}
	return true
}
