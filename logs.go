package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type LogCallerKind string

const (
	CallerKey LogCallerKind = "key"
	CallerApp LogCallerKind = "app"
)

type LogOutcome string

const (
	LogSucceeded LogOutcome = "succeeded"
	LogFailed    LogOutcome = "failed"
)

type ListLogsParams struct {
	Outcome   LogOutcome
	APIKeyID  string
	Query     string
	Direction string // "asc" or "desc"
	After     string
	Before    string
	PerPage   int
}

type Log struct {
	RequestID    string         `json:"request_id"`
	Method       string         `json:"method"`
	Path         string         `json:"path"`
	Status       int            `json:"status"`
	Summary      string         `json:"summary"`
	APIKeyID     string         `json:"api_key_id"`
	OccurredAt   time.Time      `json:"occurred_at"`
	DurationMs   int            `json:"duration_ms"`
	ErrorName    string         `json:"error_name"`
	ErrorMessage string         `json:"error_message"`
	APIKeyName   *string        `json:"api_key_name"`
	CallerKind   *LogCallerKind `json:"caller_kind"`
}

type LogPage struct {
	Data       []Log   `json:"data"`
	NextCursor *string `json:"next_cursor"`
	PrevCursor *string `json:"prev_cursor"`
}

type LogDetail struct {
	RequestID    string         `json:"request_id"`
	Method       string         `json:"method"`
	Path         string         `json:"path"`
	Status       int            `json:"status"`
	Summary      string         `json:"summary"`
	APIKeyID     string         `json:"api_key_id"`
	OccurredAt   time.Time      `json:"occurred_at"`
	DurationMs   int            `json:"duration_ms"`
	ResourceID   string         `json:"resource_id"`
	RequestBody  string         `json:"request_body"`
	ResponseBody string         `json:"response_body"`
	ResponseSize int            `json:"response_size"`
	IPAddress    string         `json:"ip_address"`
	APIKeyName   *string        `json:"api_key_name"`
	CallerKind   *LogCallerKind `json:"caller_kind"`
}

type LogService struct {
	client *Client
}

func (s *LogService) List(ctx context.Context, params ListLogsParams, opts ...RequestOption) (*LogPage, error) {
	query := url.Values{}
	setQuery(query, "outcome", string(params.Outcome))
	setQuery(query, "api_key_id", params.APIKeyID)
	setQuery(query, "query", params.Query)
	setQuery(query, "direction", params.Direction)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[LogPage](ctx, s.client, http.MethodGet, withQuery("/v1/logs", query), nil, opts)
}

func (s *LogService) Get(ctx context.Context, requestID string, opts ...RequestOption) (*LogDetail, error) {
	return call[LogDetail](ctx, s.client, http.MethodGet, buildPath("logs", requestID), nil, opts)
}
