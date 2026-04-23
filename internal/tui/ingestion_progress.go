package tui

import (
	"context"
	"fmt"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
)

func contentStatus(m map[string]any) string {
	if s := api.StringField(m, "status", "content_status", "contentStatus"); s != "" {
		return s
	}
	if d, ok := m["data"].(map[string]any); ok {
		return api.StringField(d, "status", "content_status", "contentStatus")
	}
	return ""
}

// buildIngestionProgressText returns a multi-line summary with ASCII bars per content group.
func buildIngestionProgressText(ctx context.Context, client *api.Client, domainID string) (string, error) {
	groups, err := client.ListAllContentGroups(ctx, domainID)
	if err != nil {
		return "", err
	}
	if len(groups) == 0 {
		return "(no content groups yet)", nil
	}
	var b strings.Builder
	const barW = 18
	for _, g := range groups {
		gd := api.UnwrapData(g)
		cgID := api.StringField(gd, "content_group_id", "contentGroupId", "id")
		label := api.StringField(gd, "source_location", "sourceLocation", "display_name", "displayName")
		if label == "" {
			label = cgID
		}
		if len(label) > 52 {
			label = label[:49] + "..."
		}
		contents, err := client.ListAllContents(ctx, cgID)
		if err != nil {
			fmt.Fprintf(&b, "%s\n  (could not list contents: %v)\n", label, err)
			continue
		}
		var ingested, failed, pending int
		for _, c := range contents {
			st := contentStatus(c)
			switch st {
			case "INGESTED":
				ingested++
			case "INGESTION_FAILED", "UNSUPPORTED":
				failed++
			default:
				pending++
			}
		}
		total := len(contents)
		var frac float64
		if total > 0 {
			frac = float64(ingested) / float64(total)
		}
		bar := asciiBar(frac, barW)
		fmt.Fprintf(&b, "%s\n  %s  %d/%d ingested", label, bar, ingested, total)
		if failed > 0 {
			fmt.Fprintf(&b, "  (%d failed)", failed)
		}
		if pending > 0 && failed == 0 && ingested < total {
			fmt.Fprintf(&b, "  (%d pending)", pending)
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}

func asciiBar(fraction float64, width int) string {
	if width <= 0 {
		return ""
	}
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	filled := int(fraction*float64(width) + 0.5)
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
