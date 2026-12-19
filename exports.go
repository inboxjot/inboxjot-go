package inboxjot

import (
	"context"
	"net/http"
	"time"
)

type ExportKind string

const (
	ExportContacts          ExportKind = "contacts"
	ExportEmails            ExportKind = "emails"
	ExportSuppressions      ExportKind = "suppressions"
	ExportLogs              ExportKind = "logs"
	ExportAuditEvents       ExportKind = "audit_events"
	ExportWebhookDeliveries ExportKind = "webhook_deliveries"
	ExportAnalytics         ExportKind = "analytics"
	ExportMessages          ExportKind = "messages"
)

// ExportFilters holds the filters of every export kind. Kind says which ones apply.
type ExportFilters struct {
	Query       string      `json:"query,omitempty"`
	Status      string      `json:"status,omitempty"`
	SegmentID   string      `json:"segment_id,omitempty"`
	StatusOp    string      `json:"status_op,omitempty"`
	Source      EmailSource `json:"source,omitempty"`
	SentAfter   string      `json:"sent_after,omitempty"`
	SentBefore  string      `json:"sent_before,omitempty"`
	Sort        string      `json:"sort,omitempty"`
	Direction   string      `json:"direction,omitempty"`
	Format      string      `json:"format,omitempty"`
	IDs         []string    `json:"ids,omitempty"`
	Reason      string      `json:"reason,omitempty"`
	Outcome     string      `json:"outcome,omitempty"`
	APIKeyID    string      `json:"api_key_id,omitempty"`
	Category    string      `json:"category,omitempty"`
	EndpointID  string      `json:"endpoint_id,omitempty"`
	EventType   string      `json:"event_type,omitempty"`
	From        string      `json:"from,omitempty"`
	To          string      `json:"to,omitempty"`
	TimeZone    string      `json:"timezone,omitempty"`
	DomainIDs   []string    `json:"domain_ids,omitempty"`
	EmailKind   string      `json:"email_kind,omitempty"`
	EmailSource string      `json:"email_source,omitempty"`
	InboxID     string      `json:"inbox_id,omitempty"`
	Search      string      `json:"search,omitempty"`
	Tag         string      `json:"tag,omitempty"`
}

type CreateExportParams struct {
	Kind    ExportKind    `json:"kind"`
	Filters ExportFilters `json:"filters"`
}

type Export struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	Status      string     `json:"status"` // "queued", "exporting", "completed" or "failed"
	FileName    string     `json:"file_name"`
	RowCount    int        `json:"row_count"`
	Error       *string    `json:"error"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
	DownloadURL *string    `json:"download_url"`
}

type ExportService struct {
	client *Client
}

func (s *ExportService) List(ctx context.Context, opts ...RequestOption) ([]Export, error) {
	return callList[Export](ctx, s.client, http.MethodGet, "/v1/exports", opts)
}

func (s *ExportService) Create(ctx context.Context, params CreateExportParams, opts ...RequestOption) (*Export, error) {
	return call[Export](ctx, s.client, http.MethodPost, "/v1/exports", params, opts)
}

func (s *ExportService) Get(ctx context.Context, exportID string, opts ...RequestOption) (*Export, error) {
	return call[Export](ctx, s.client, http.MethodGet, buildPath("exports", exportID), nil, opts)
}
