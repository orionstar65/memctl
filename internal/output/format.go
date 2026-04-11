package output

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"gopkg.in/yaml.v3"
)

// Render writes v to stdout using table (default), json, or yaml.
func Render(format string, v any) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	case "yaml", "yml":
		enc := yaml.NewEncoder(os.Stdout)
		enc.SetIndent(2)
		return enc.Encode(v)
	default:
		rows, ok := v.([]map[string]any)
		if !ok {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(v)
		}
		TableMaps(rows)
		return nil
	}
}

// TableMaps prints a tab-separated table using a stable column order inferred from rows.
func TableMaps(rows []map[string]any) {
	if len(rows) == 0 {
		fmt.Fprintln(os.Stdout, "(empty)")
		return
	}
	cols := columnOrder(rows)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, strings.Join(cols, "\t"))
	for _, r := range rows {
		var cells []string
		for _, c := range cols {
			cells = append(cells, stringify(r[c]))
		}
		fmt.Fprintln(w, strings.Join(cells, "\t"))
	}
	_ = w.Flush()
}

func columnOrder(rows []map[string]any) []string {
	priority := []string{
		"collection_id", "collectionId", "kd_succession_id",
		"display_name", "displayName", "name",
		"knowledge_domain_id", "knowledgeDomainId",
		"content_group_id", "contentGroupId",
		"status", "workflow_status", "workflowStatus",
	}
	keys := map[string]struct{}{}
	for _, r := range rows {
		for k := range r {
			keys[k] = struct{}{}
		}
	}
	var out []string
	for _, p := range priority {
		if _, ok := keys[p]; ok {
			out = append(out, p)
			delete(keys, p)
		}
	}
	var rest []string
	for k := range keys {
		rest = append(rest, k)
	}
	sort.Strings(rest)
	return append(out, rest...)
}

func stringify(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%g", t)
	case bool:
		return fmt.Sprintf("%t", t)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}
