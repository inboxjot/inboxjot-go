package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type SuppressionReason string

const (
	SuppressionBounce    SuppressionReason = "bounce"
	SuppressionComplaint SuppressionReason = "complaint"
	SuppressionManual    SuppressionReason = "manual"
)

type SuppressionScope string

const (
	SuppressionScopeAll       SuppressionScope = "all"
	SuppressionScopeMarketing SuppressionScope = "marketing"
)

type SuppressionSource string

const (
	SuppressionSourceUser      SuppressionSource = "user"
	SuppressionSourceAPI       SuppressionSource = "api"
	SuppressionSourceDashboard SuppressionSource = "dashboard"
)

type ListSuppressionsParams struct {
	Reason    SuppressionReason
	Query     string
	Sort      string // "added" or "email"
	Direction string // "asc" or "desc"
	After     string
	Before    string
	PerPage   int
}

type CreateSuppressionsParams struct {
	Emails []string `json:"emails"`
}

type Suppression struct {
	ID            string             `json:"id"`
	Email         string             `json:"email"`
	Reason        SuppressionReason  `json:"reason"`
	Scope         SuppressionScope   `json:"scope"`
	ExpiresAt     *time.Time         `json:"expires_at"`
	Details       *string            `json:"details"`
	Source        *SuppressionSource `json:"source"`
	CreatorName   *string            `json:"creator_name"`
	SourceEmailID *string            `json:"source_email_id"`
	CreatedAt     time.Time          `json:"created_at"`
}

type SuppressionPage struct {
	Data       []Suppression `json:"data"`
	NextCursor *string       `json:"next_cursor"`
	PrevCursor *string       `json:"prev_cursor"`
}

type CreatedSuppressions struct {
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
}

type SuppressionService struct {
	client *Client
}

func (s *SuppressionService) List(ctx context.Context, params ListSuppressionsParams, opts ...RequestOption) (*SuppressionPage, error) {
	query := url.Values{}
	setQuery(query, "reason", string(params.Reason))
	setQuery(query, "query", params.Query)
	setQuery(query, "sort", params.Sort)
	setQuery(query, "direction", params.Direction)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[SuppressionPage](ctx, s.client, http.MethodGet, withQuery("/v1/suppressions", query), nil, opts)
}

func (s *SuppressionService) Create(ctx context.Context, params CreateSuppressionsParams, opts ...RequestOption) (*CreatedSuppressions, error) {
	return call[CreatedSuppressions](ctx, s.client, http.MethodPost, "/v1/suppressions", params, opts)
}

func (s *SuppressionService) Delete(ctx context.Context, suppressionID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodDelete, buildPath("suppressions", suppressionID), nil, opts)
}
