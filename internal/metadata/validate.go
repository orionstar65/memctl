package metadata

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// NormalizeDataType converts JSON metadata field data_type (string or numeric enum) to a canonical name.
func NormalizeDataType(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	if n, ok := v.(float64); ok {
		i := int(n)
		names := []string{
			"DATATYPE_UNSPECIFIED",
			"STRING",
			"BOOLEAN",
			"INTEGER",
			"DECIMAL",
			"DATETIME",
			"DATETIME_EPOCH",
		}
		if i >= 0 && i < len(names) {
			return names[i]
		}
	}
	return fmt.Sprintf("%v", v)
}

// ParseValuesForField parses CLI --value inputs into native values matching dataType (org MetadataField.data_type).
// For isArray, accepts repeated flags or a single JSON array string.
func ParseValuesForField(dataType string, isArray bool, raw []string) (any, error) {
	dataType = strings.TrimSpace(dataType)
	if len(raw) == 0 {
		return nil, fmt.Errorf("at least one --value is required")
	}
	if isArray {
		if len(raw) == 1 {
			s := strings.TrimSpace(raw[0])
			if strings.HasPrefix(s, "[") {
				var arr []any
				if err := json.Unmarshal([]byte(s), &arr); err != nil {
					return nil, fmt.Errorf("parse JSON array for --value: %w", err)
				}
				out := make([]any, 0, len(arr))
				for _, el := range arr {
					cv, err := coerceScalar(dataType, el)
					if err != nil {
						return nil, err
					}
					out = append(out, cv)
				}
				return out, nil
			}
		}
		out := make([]any, 0, len(raw))
		for _, s := range raw {
			cv, err := coerceScalar(dataType, s)
			if err != nil {
				return nil, err
			}
			out = append(out, cv)
		}
		return out, nil
	}
	if len(raw) != 1 {
		return nil, fmt.Errorf("this field is not an array; pass exactly one --value")
	}
	return coerceScalar(dataType, raw[0])
}

func coerceScalar(dataType string, v any) (any, error) {
	switch strings.TrimSpace(dataType) {
	case "STRING":
		return fmt.Sprintf("%v", v), nil
	case "BOOLEAN":
		s := strings.TrimSpace(fmt.Sprintf("%v", v))
		switch strings.ToLower(s) {
		case "true", "1", "yes", "y":
			return true, nil
		case "false", "0", "no", "n":
			return false, nil
		default:
			return nil, fmt.Errorf("invalid boolean %q (use true|false|1|0|yes|no)", s)
		}
	case "INTEGER":
		s := strings.TrimSpace(fmt.Sprintf("%v", v))
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q", s)
		}
		return float64(n), nil // JSON number
	case "DECIMAL":
		s := strings.TrimSpace(fmt.Sprintf("%v", v))
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid decimal %q", s)
		}
		return f, nil
	case "DATETIME":
		s := strings.TrimSpace(fmt.Sprintf("%v", v))
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			return nil, fmt.Errorf("invalid datetime %q (use RFC3339)", s)
		}
		return t.Format(time.RFC3339), nil
	case "DATETIME_EPOCH":
		s := strings.TrimSpace(fmt.Sprintf("%v", v))
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid epoch number %q", s)
		}
		sec := n
		if n > 1e12 {
			sec = n / 1000
		}
		if sec != math.Trunc(sec) {
			return nil, fmt.Errorf("epoch seconds must be whole seconds")
		}
		// int64 so ParsedToValueStrings uses decimal digits (not %v scientific notation on float64).
		return int64(sec), nil
	default:
		return nil, fmt.Errorf("unsupported data type %q", dataType)
	}
}
