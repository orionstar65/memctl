package service

import (
	"context"
	"strings"

	"bitbucket.org/pryoninc/memctl/internal/api"
)

// FailureItem is one failed ingestion item for CLI export and messaging.
type FailureItem struct {
	SourceLocation string `json:"source_location"`
	ContentGroupID string `json:"content_group_id"`
	ErrorMessage   string `json:"error_message"`
	Status         string `json:"status"`
}

// IngestionOutcome summarizes per-content ingestion results for a domain.
type IngestionOutcome struct {
	Ingested int
	Failed   int
	Failures []FailureItem
}

// ShouldActivate returns true when at least one document ingested successfully.
func (o IngestionOutcome) ShouldActivate() bool {
	return o.Ingested > 0
}

// CLIExitCode returns 0 (full success), 1 (total failure), or 3 (partial success).
func (o IngestionOutcome) CLIExitCode() int {
	if o.Ingested == 0 {
		return 1
	}
	if o.Failed > 0 {
		return 3
	}
	return 0
}

// CollectIngestionOutcome walks content groups and contents after ingestion completes.
func CollectIngestionOutcome(ctx context.Context, client *api.Client, domainID string) (*IngestionOutcome, error) {
	groups, err := client.ListAllContentGroups(ctx, domainID)
	if err != nil {
		return nil, err
	}
	out := &IngestionOutcome{}
	for _, g := range groups {
		gd := api.UnwrapData(g)
		cgID := api.StringField(gd, "content_group_id", "contentGroupId", "id")
		srcLoc := api.StringField(gd, "source_location", "sourceLocation")
		if srcLoc == "" {
			srcLoc = api.StringField(gd, "display_name", "displayName")
		}
		if cgID == "" {
			continue
		}
		contents, err := client.ListAllContents(ctx, cgID)
		if err != nil {
			return nil, err
		}
		for _, c := range contents {
			st := contentRecordStatus(c)
			switch st {
			case "INGESTED":
				out.Ingested++
			case "INGESTION_FAILED", "UNSUPPORTED":
				out.Failed++
				out.Failures = append(out.Failures, FailureItem{
					SourceLocation: firstNonEmpty(srcLoc, api.StringField(c, "source_location", "sourceLocation")),
					ContentGroupID: cgID,
					ErrorMessage:   api.StringField(c, "error_message", "errorMessage", "failure_reason", "failureReason"),
					Status:         st,
				})
			default:
				if strings.EqualFold(st, "INGESTING") || st == "" || st == "UNKNOWN" || st == "CONFIGURED" {
					continue
				}
				if strings.Contains(strings.ToLower(st), "fail") {
					out.Failed++
					out.Failures = append(out.Failures, FailureItem{
						SourceLocation: srcLoc,
						ContentGroupID: cgID,
						ErrorMessage:   api.StringField(c, "error_message", "errorMessage"),
						Status:         st,
					})
				}
			}
		}
	}
	return out, nil
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func contentRecordStatus(m map[string]any) string {
	if s := api.StringField(m, "status", "content_status", "contentStatus"); s != "" {
		return s
	}
	if d, ok := m["data"].(map[string]any); ok {
		return api.StringField(d, "status", "content_status", "contentStatus")
	}
	return ""
}
