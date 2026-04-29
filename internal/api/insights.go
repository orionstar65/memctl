package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// BuildUpdateCollectionGroupBody builds a PATCH body for UpdateCollectionGroup with field mask paths
// matching only the fields the caller explicitly updates.
func BuildUpdateCollectionGroupBody(collectionGroupID string, displayName *string, collectionIDs *[]string) ([]byte, error) {
	if displayName == nil && collectionIDs == nil {
		return nil, fmt.Errorf("at least one of --display-name or --collection-ids is required")
	}
	paths := make([]string, 0, 2)
	data := map[string]any{}
	if displayName != nil {
		data["display_name"] = *displayName
		paths = append(paths, "data.display_name")
	}
	if collectionIDs != nil {
		data["collection_ids"] = *collectionIDs
		paths = append(paths, "data.collection_ids")
	}
	body := map[string]any{
		"collection_group_id": collectionGroupID,
		"data":                data,
		"update_mask": map[string]any{
			"paths": paths,
		},
	}
	return json.Marshal(body)
}

// BuildCreateInsightsBody wraps optional InsightsConfig JSON (object or empty) as CreateInsightsRequest.
func BuildCreateInsightsBody(configJSON []byte) ([]byte, error) {
	if len(configJSON) == 0 || strings.TrimSpace(string(configJSON)) == "" || strings.TrimSpace(string(configJSON)) == "{}" {
		return []byte("{}"), nil
	}
	var cfg map[string]any
	if err := json.Unmarshal(configJSON, &cfg); err != nil {
		return nil, fmt.Errorf("ingest config must be JSON object: %w", err)
	}
	wrapped := map[string]any{"data": cfg}
	return json.Marshal(wrapped)
}

func insightsDecodeObject(raw []byte, status int) (map[string]any, error) {
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	return DecodeObject(raw)
}

// --- Collection groups ---

// ListInsightsCollectionGroups returns one page of collection groups.
func (c *Client) ListInsightsCollectionGroups(ctx context.Context, pageSize int32, pageToken string) ([]byte, error) {
	q := url.Values{}
	if pageSize > 0 {
		q.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	raw, status, err := c.GetInsights(ctx, "/collection-groups", q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllInsightsCollectionGroups fetches every page of collection groups.
func (c *Client) ListAllInsightsCollectionGroups(ctx context.Context, pageSize int32) ([]map[string]any, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	var all []map[string]any
	tok := ""
	for {
		raw, err := c.ListInsightsCollectionGroups(ctx, pageSize, tok)
		if err != nil {
			return nil, err
		}
		items, next, err := PageItems(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}

// GetInsightsCollectionGroup returns GET /collection-groups/{id} as decoded JSON.
func (c *Client) GetInsightsCollectionGroup(ctx context.Context, collectionGroupID string) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID)
	raw, status, err := c.GetInsights(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// GetInsightsCollectionGroupFull returns GET /collection-groups/{id}/full (ingest envelope).
func (c *Client) GetInsightsCollectionGroupFull(ctx context.Context, collectionGroupID string) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/full"
	raw, status, err := c.GetInsights(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// CreateInsightsCollectionGroup POST /collection-groups.
func (c *Client) CreateInsightsCollectionGroup(ctx context.Context, displayName string, collectionIDs []string) (map[string]any, error) {
	body, err := json.Marshal(map[string]any{
		"display_name":   displayName,
		"collection_ids": collectionIDs,
	})
	if err != nil {
		return nil, err
	}
	raw, status, err := c.PostInsightsJSON(ctx, "/collection-groups", body)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// UpdateInsightsCollectionGroup PATCH /collection-groups/{id}.
func (c *Client) UpdateInsightsCollectionGroup(ctx context.Context, collectionGroupID string, patchBody []byte) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID)
	raw, status, err := c.PatchInsightsJSON(ctx, path, patchBody)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// DeleteInsightsCollectionGroup DELETE /collection-groups/{id}.
func (c *Client) DeleteInsightsCollectionGroup(ctx context.Context, collectionGroupID string) error {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID)
	raw, status, err := c.DeleteInsights(ctx, path)
	if err != nil {
		return err
	}
	if status >= 400 {
		return &StatusError{StatusCode: status, Body: string(raw)}
	}
	return nil
}

// TriggerInsightsIngest POST /collection-groups/{id}/ingest.
func (c *Client) TriggerInsightsIngest(ctx context.Context, collectionGroupID string, body []byte) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/ingest"
	raw, status, err := c.PostInsightsJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// --- Documents ---

func (c *Client) listInsightsDocumentsPage(ctx context.Context, collectionGroupID string, orderBy, filter string, pageSize int32, pageToken string) ([]byte, error) {
	q := url.Values{}
	if orderBy != "" {
		q.Set("order_by", orderBy)
	}
	if filter != "" {
		q.Set("filter", filter)
	}
	if pageSize > 0 {
		q.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/documents"
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllInsightsDocuments follows pagination for documents in a collection group.
func (c *Client) ListAllInsightsDocuments(ctx context.Context, collectionGroupID, orderBy, filter string, pageSize int32) ([]map[string]any, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	var all []map[string]any
	tok := ""
	for {
		raw, err := c.listInsightsDocumentsPage(ctx, collectionGroupID, orderBy, filter, pageSize, tok)
		if err != nil {
			return nil, err
		}
		items, next, err := PageItems(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}

// GetInsightsDocument GET document detail.
func (c *Client) GetInsightsDocument(ctx context.Context, collectionGroupID, documentID string) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/documents/" + url.PathEscape(documentID)
	raw, status, err := c.GetInsights(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// ListInsightsDocumentChunks lists chunks for a document (single response page per API).
func (c *Client) ListInsightsDocumentChunks(ctx context.Context, collectionGroupID, documentID, filter string) ([]map[string]any, error) {
	q := url.Values{}
	if filter != "" {
		q.Set("filter", filter)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/documents/" + url.PathEscape(documentID) + "/chunks"
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	items, _, err := PageItems(raw)
	if err != nil {
		return nil, err
	}
	return items, nil
}

// --- Chunks ---

func (c *Client) listInsightsChunksPage(ctx context.Context, collectionGroupID, filter string, pageSize int32, pageToken string) ([]byte, error) {
	q := url.Values{}
	if filter != "" {
		q.Set("filter", filter)
	}
	if pageSize > 0 {
		q.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/chunks"
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllInsightsChunks aggregates paginated chunks for a collection group.
func (c *Client) ListAllInsightsChunks(ctx context.Context, collectionGroupID, filter string, pageSize int32) ([]map[string]any, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	var all []map[string]any
	tok := ""
	for {
		raw, err := c.listInsightsChunksPage(ctx, collectionGroupID, filter, pageSize, tok)
		if err != nil {
			return nil, err
		}
		items, next, err := PageItems(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}

// GetInsightsChunk GET chunk detail.
func (c *Client) GetInsightsChunk(ctx context.Context, collectionGroupID, chunkID string) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/chunks/" + url.PathEscape(chunkID)
	raw, status, err := c.GetInsights(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// --- Topics ---

func (c *Client) listInsightsTopicsPage(ctx context.Context, collectionGroupID string, pageSize int32, pageToken string) ([]byte, error) {
	q := url.Values{}
	if pageSize > 0 {
		q.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/topics"
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllInsightsTopics aggregates all topics for a collection group.
func (c *Client) ListAllInsightsTopics(ctx context.Context, collectionGroupID string, pageSize int32) ([]map[string]any, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	var all []map[string]any
	tok := ""
	for {
		raw, err := c.listInsightsTopicsPage(ctx, collectionGroupID, pageSize, tok)
		if err != nil {
			return nil, err
		}
		items, next, err := PageItems(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}

// GetInsightsTopic GET topic detail.
func (c *Client) GetInsightsTopic(ctx context.Context, collectionGroupID, topicID string) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/topics/" + url.PathEscape(topicID)
	raw, status, err := c.GetInsights(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// GetInsightsTopicHierarchy GET topic tree.
func (c *Client) GetInsightsTopicHierarchy(ctx context.Context, collectionGroupID string) (map[string]any, error) {
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/topic-hierarchy"
	raw, status, err := c.GetInsights(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// UpdateInsightsTopicLabel PATCH topic label.
func (c *Client) UpdateInsightsTopicLabel(ctx context.Context, collectionGroupID, topicID, newLabel string) (map[string]any, error) {
	body, err := json.Marshal(map[string]any{"new_label": newLabel})
	if err != nil {
		return nil, err
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/topics/" + url.PathEscape(topicID)
	raw, status, err := c.PatchInsightsJSON(ctx, path, body)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

// ListInsightsTopicDocuments lists documents for a topic (single response; no paging in proto).
func (c *Client) ListInsightsTopicDocuments(ctx context.Context, collectionGroupID, topicID, filter string) ([]map[string]any, error) {
	q := url.Values{}
	if filter != "" {
		q.Set("filter", filter)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/topics/" + url.PathEscape(topicID) + "/documents"
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	items, _, err := PageItems(raw)
	if err != nil {
		return nil, err
	}
	return items, nil
}

// --- Metadata fields ---

func (c *Client) listInsightsMetadataFieldsPage(ctx context.Context, collectionGroupID, sort string, pageSize int32, pageToken string) ([]byte, error) {
	q := url.Values{}
	if sort != "" {
		q.Set("sort", sort)
	}
	if pageSize > 0 {
		q.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/metadata-fields"
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllInsightsMetadataFields aggregates metadata field summaries for a collection group.
func (c *Client) ListAllInsightsMetadataFields(ctx context.Context, collectionGroupID, sort string, pageSize int32) ([]map[string]any, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	var all []map[string]any
	tok := ""
	for {
		raw, err := c.listInsightsMetadataFieldsPage(ctx, collectionGroupID, sort, pageSize, tok)
		if err != nil {
			return nil, err
		}
		items, next, err := PageItems(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}

// GetInsightsMetadataField GET value list for a metadata field.
func (c *Client) GetInsightsMetadataField(ctx context.Context, collectionGroupID, metadataFieldID, search string) (map[string]any, error) {
	q := url.Values{}
	if search != "" {
		q.Set("search", search)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/metadata-fields/" + url.PathEscape(metadataFieldID)
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	return insightsDecodeObject(raw, status)
}

func (c *Client) listInsightsMetadataFieldFullPage(ctx context.Context, collectionGroupID, metadataFieldID, sort, filter string, pageSize int32, pageToken string) ([]byte, error) {
	q := url.Values{}
	if sort != "" {
		q.Set("sort", sort)
	}
	if filter != "" {
		q.Set("filter", filter)
	}
	if pageSize > 0 {
		q.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	if pageToken != "" {
		q.Set("page_token", pageToken)
	}
	path := "/collection-groups/" + url.PathEscape(collectionGroupID) + "/metadata-fields/" + url.PathEscape(metadataFieldID) + "/full"
	raw, status, err := c.GetInsights(ctx, path, q)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, &StatusError{StatusCode: status, Body: string(raw)}
	}
	return raw, nil
}

// ListAllInsightsMetadataFieldFull aggregates full metadata field value rows.
func (c *Client) ListAllInsightsMetadataFieldFull(ctx context.Context, collectionGroupID, metadataFieldID, sort, filter string, pageSize int32) ([]map[string]any, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	var all []map[string]any
	tok := ""
	for {
		raw, err := c.listInsightsMetadataFieldFullPage(ctx, collectionGroupID, metadataFieldID, sort, filter, pageSize, tok)
		if err != nil {
			return nil, err
		}
		items, next, err := PageItems(raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == "" {
			break
		}
		tok = next
	}
	return all, nil
}
