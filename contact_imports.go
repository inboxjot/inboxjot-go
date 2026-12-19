package inboxjot

import (
	"context"
	"net/http"
	"time"
)

type CreateImportUploadURLParams struct {
	ContentType string `json:"content_type"` // "text/csv" or "application/vnd.ms-excel"
	Size        int64  `json:"size"`
}

type ImportUploadTarget struct {
	UploadURL string `json:"upload_url"`
	Key       string `json:"key"`
}

// CreateContactImportParams starts an import. Mapping holds each column name and the
// contact field it fills. A nil field skips the column.
type CreateContactImportParams struct {
	FileKey      string             `json:"file_key"`
	FileName     string             `json:"file_name"`
	TotalRows    int                `json:"total_rows"`
	Mapping      map[string]*string `json:"mapping"`
	SegmentID    string             `json:"segment_id,omitempty"`
	TopicID      string             `json:"topic_id,omitempty"`
	TopicConsent *bool              `json:"topic_consent,omitempty"`
}

type ContactImportError struct {
	Row    int    `json:"row"`
	Email  string `json:"email"`
	Reason string `json:"reason"`
}

type ContactImport struct {
	ID            string               `json:"id"`
	WorkspaceID   string               `json:"workspace_id"`
	FileName      string               `json:"file_name"`
	FileKey       *string              `json:"file_key"`
	Mapping       map[string]*string   `json:"mapping"`
	Status        string               `json:"status"` // "queued", "importing", "completed" or "failed"
	TotalRows     int                  `json:"total_rows"`
	ProcessedRows int                  `json:"processed_rows"`
	CreatedCount  int                  `json:"created_count"`
	UpdatedCount  int                  `json:"updated_count"`
	SkippedCount  int                  `json:"skipped_count"`
	Errors        []ContactImportError `json:"errors"`
	CreatorID     string               `json:"creator_id"`
	CompletedAt   *time.Time           `json:"completed_at"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
	SegmentID     *string              `json:"segment_id"`
	TopicID       *string              `json:"topic_id"`
}

type ContactImportService struct {
	client *Client
}

func (s *ContactImportService) List(ctx context.Context, opts ...RequestOption) ([]ContactImport, error) {
	return callList[ContactImport](ctx, s.client, http.MethodGet, "/v1/contact-imports", opts)
}

func (s *ContactImportService) CreateUploadURL(ctx context.Context, params CreateImportUploadURLParams, opts ...RequestOption) (*ImportUploadTarget, error) {
	return call[ImportUploadTarget](ctx, s.client, http.MethodPost, "/v1/contact-imports/presign", params, opts)
}

func (s *ContactImportService) Create(ctx context.Context, params CreateContactImportParams, opts ...RequestOption) (*ContactImport, error) {
	return call[ContactImport](ctx, s.client, http.MethodPost, "/v1/contact-imports", params, opts)
}

func (s *ContactImportService) Get(ctx context.Context, importID string, opts ...RequestOption) (*ContactImport, error) {
	return call[ContactImport](ctx, s.client, http.MethodGet, buildPath("contact-imports", importID), nil, opts)
}
