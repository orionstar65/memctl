package metadata

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// TagFile is the dedicated tagging file schema (YAML/JSON).
type TagFile struct {
	Collection string     `json:"collection" yaml:"collection"`
	Entries    []TagEntry `json:"entries" yaml:"entries"`
}

// TagEntry is one logical tagging entry (field + values + content targets).
type TagEntry struct {
	Field   string   `json:"field" yaml:"field"`
	Values  []string `json:"values" yaml:"values"`
	Content struct {
		IDs  []string `json:"ids" yaml:"ids"`
		URLs []string `json:"urls" yaml:"urls"`
	} `json:"content" yaml:"content"`
}

// ParseTagFilePath loads YAML or JSON from path based on extension or format override.
func ParseTagFilePath(path, format string) (*TagFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseTagFileBytes(b, pickFormat(path, format))
}

func pickFormat(path, override string) string {
	if strings.TrimSpace(override) != "" {
		return strings.ToLower(strings.TrimSpace(override))
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	default:
		return "yaml"
	}
}

// ParseTagFileBytes unmarshals YAML or JSON.
func ParseTagFileBytes(b []byte, format string) (*TagFile, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "yaml"
	}
	var f TagFile
	switch format {
	case "json":
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, err
		}
	case "yaml", "yml":
		if err := yaml.Unmarshal(b, &f); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported format %q", format)
	}
	if err := validateTagFile(&f); err != nil {
		return nil, err
	}
	return &f, nil
}

func validateTagFile(f *TagFile) error {
	if strings.TrimSpace(f.Collection) == "" {
		return fmt.Errorf("missing collection")
	}
	if len(f.Entries) == 0 {
		return fmt.Errorf("missing entries")
	}
	for i, e := range f.Entries {
		if strings.TrimSpace(e.Field) == "" {
			return fmt.Errorf("entries[%d]: missing field", i)
		}
		if len(e.Values) == 0 {
			return fmt.Errorf("entries[%d]: missing values", i)
		}
		if len(e.Content.IDs) == 0 && len(e.Content.URLs) == 0 {
			return fmt.Errorf("entries[%d]: content must include ids and/or urls", i)
		}
	}
	return nil
}

// CSVTagRow is one row from the scalar CSV schema.
type CSVTagRow struct {
	Field      string
	Value      string
	ContentID  string
	ContentURL string
	SourceLine int
}

// ParseTagCSV reads scalar tagging CSV (field,value,content_id,content_url).
func ParseTagCSV(r io.Reader) ([]CSVTagRow, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if err != nil {
		return nil, err
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	req := []string{"field", "value", "content_id", "content_url"}
	for _, k := range req {
		if _, ok := idx[k]; !ok {
			return nil, fmt.Errorf("csv: missing column %q", k)
		}
	}
	var rows []CSVTagRow
	line := 1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		line++
		row := CSVTagRow{
			Field:      strings.TrimSpace(rec[idx["field"]]),
			Value:      strings.TrimSpace(rec[idx["value"]]),
			ContentID:  strings.TrimSpace(rec[idx["content_id"]]),
			ContentURL: strings.TrimSpace(rec[idx["content_url"]]),
			SourceLine: line,
		}
		if row.Field == "" || row.Value == "" {
			return nil, fmt.Errorf("csv line %d: field and value are required", line)
		}
		if (row.ContentID == "") == (row.ContentURL == "") {
			return nil, fmt.Errorf("csv line %d: exactly one of content_id or content_url must be set", line)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// ChunkSize returns the configured batch size (default 200).
func ChunkSize() int {
	// Avoid importing viper here — callers pass size from cmd.
	return 200
}
