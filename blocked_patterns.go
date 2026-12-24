package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type ListBlockedPatternsParams struct {
	Query     string
	Sort      string // "created", "updated" or "pattern"
	Direction string // "asc" or "desc"
	After     string
	Before    string
	PerPage   int
}

type CreateBlockedPatternParams struct {
	// Pattern is an email address with 1 to 5 wildcards, such as *@example.com.
	Pattern     string `json:"pattern"`
	Description string `json:"description,omitempty"`
}

type UpdateBlockedPatternParams struct {
	Description Nullable[string] `json:"description,omitzero"`
}

type BlockedPattern struct {
	ID          string    `json:"id"`
	Pattern     string    `json:"pattern"`
	Description *string   `json:"description"`
	CreatorName *string   `json:"creator_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type BlockedPatternPage struct {
	Data       []BlockedPattern `json:"data"`
	NextCursor *string          `json:"next_cursor"`
	PrevCursor *string          `json:"prev_cursor"`
}

type BlockedPatternService struct {
	client *Client
}

func (s *BlockedPatternService) List(ctx context.Context, params ListBlockedPatternsParams, opts ...RequestOption) (*BlockedPatternPage, error) {
	query := url.Values{}
	setQuery(query, "query", params.Query)
	setQuery(query, "sort", params.Sort)
	setQuery(query, "direction", params.Direction)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[BlockedPatternPage](ctx, s.client, http.MethodGet, withQuery("/v1/blocked-patterns", query), nil, opts)
}

func (s *BlockedPatternService) Create(ctx context.Context, params CreateBlockedPatternParams, opts ...RequestOption) (*BlockedPattern, error) {
	return call[BlockedPattern](ctx, s.client, http.MethodPost, "/v1/blocked-patterns", params, opts)
}

func (s *BlockedPatternService) Update(ctx context.Context, blockedPatternID string, params UpdateBlockedPatternParams, opts ...RequestOption) (*BlockedPattern, error) {
	return call[BlockedPattern](ctx, s.client, http.MethodPatch, buildPath("blocked-patterns", blockedPatternID), params, opts)
}

func (s *BlockedPatternService) Delete(ctx context.Context, blockedPatternID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodDelete, buildPath("blocked-patterns", blockedPatternID), nil, opts)
}
