package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type InboxDestination string

const (
	DestinationWebhook InboxDestination = "webhook"
	DestinationAPI     InboxDestination = "api"
	DestinationForward InboxDestination = "forward"
)

type InboxStatus string

const (
	InboxReceiving InboxStatus = "receiving"
	InboxPaused    InboxStatus = "paused"
	InboxPending   InboxStatus = "pending"
)

type ForwardStatus string

const (
	ForwardAwaitingApproval ForwardStatus = "awaiting_approval"
	ForwardPending          ForwardStatus = "pending"
	ForwardConfirmed        ForwardStatus = "confirmed"
)

type CreateInboxParams struct {
	Name              string           `json:"name"`
	LocalPart         string           `json:"local_part"`
	DomainID          string           `json:"domain_id,omitempty"`
	Destination       InboxDestination `json:"destination"`
	WebhookEndpointID string           `json:"webhook_endpoint_id,omitempty"`
	ForwardTo         string           `json:"forward_to,omitempty"`
}

type UpdateInboxParams struct {
	Name              string           `json:"name,omitempty"`
	LocalPart         string           `json:"local_part,omitempty"`
	DomainID          Nullable[string] `json:"domain_id,omitzero"`
	Destination       InboxDestination `json:"destination,omitempty"`
	WebhookEndpointID Nullable[string] `json:"webhook_endpoint_id,omitzero"`
	ForwardTo         Nullable[string] `json:"forward_to,omitzero"`
	Paused            *bool            `json:"paused,omitempty"`
}

type ListInboxesParams struct {
	Search  string
	After   string
	Before  string
	PerPage int
}

type InboxWebhookEndpoint struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
	URL  *string `json:"url"`
}

type InboxForwardApprover struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type InboxPausedBy struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type InboxStats struct {
	Received         int64      `json:"received"`
	Failed           int64      `json:"failed"`
	Held             int64      `json:"held"`
	LastMessageAt    *time.Time `json:"last_message_at"`
	ReceivedLastDay  int64      `json:"received_last_day"`
	DeliveredLastDay int64      `json:"delivered_last_day"`
	SpamLastDay      int64      `json:"spam_last_day"`
	AvgDeliveryMs    *int64     `json:"avg_delivery_ms"`
}

type Inbox struct {
	ID              string                `json:"id"`
	Name            string                `json:"name"`
	LocalPart       string                `json:"local_part"`
	DomainID        *string               `json:"domain_id"`
	Address         string                `json:"address"`
	Host            string                `json:"host"`
	Destination     InboxDestination      `json:"destination"`
	WebhookEndpoint *InboxWebhookEndpoint `json:"webhook_endpoint"`
	ForwardTo       *string               `json:"forward_to"`
	ForwardStatus   *ForwardStatus        `json:"forward_status"`
	ForwardApprover *InboxForwardApprover `json:"forward_approver"`
	Status          InboxStatus           `json:"status"`
	PausedAt        *time.Time            `json:"paused_at"`
	PausedBy        *InboxPausedBy        `json:"paused_by"`
	Stats           InboxStats            `json:"stats"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
}

type InboxPage struct {
	Data       []Inbox `json:"data"`
	NextCursor *string `json:"next_cursor"`
	PrevCursor *string `json:"prev_cursor"`
	Total      int64   `json:"total"`
}

type InboundStatsParams struct {
	From     string // YYYY-MM-DD
	To       string // YYYY-MM-DD
	TimeZone string
	InboxID  string
	Compare  bool
}

type InboundStatTotals struct {
	Received      int64 `json:"received"`
	Delivered     int64 `json:"delivered"`
	Webhook       int64 `json:"webhook"`
	API           int64 `json:"api"`
	Forwarded     int64 `json:"forwarded"`
	Spam          int64 `json:"spam"`
	Virus         int64 `json:"virus"`
	AuthFailed    int64 `json:"auth_failed"`
	Failed        int64 `json:"failed"`
	Rejected      int64 `json:"rejected"`
	ActiveInboxes int64 `json:"active_inboxes"`
}

type InboundDailyStat struct {
	Day string `json:"day"`
	InboundStatTotals
}

type InboundStats struct {
	From        string                `json:"from"`
	To          string                `json:"to"`
	TimeZone    string                `json:"tz"`
	Stats       []InboundDailyStat    `json:"stats"`
	Total       InboundStatTotals     `json:"total"`
	Previous    *InboundPreviousStats `json:"previous"`
	RefreshedAt string                `json:"refreshed_at"`
}

type InboundPreviousStats struct {
	From  string             `json:"from"`
	To    string             `json:"to"`
	Stats []InboundDailyStat `json:"stats"`
	Total InboundStatTotals  `json:"total"`
}

type InboxService struct {
	client *Client
}

func (s *InboxService) List(ctx context.Context, params ListInboxesParams, opts ...RequestOption) (*InboxPage, error) {
	query := url.Values{}
	setQuery(query, "search", params.Search)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[InboxPage](ctx, s.client, http.MethodGet, withQuery("/v1/inboxes", query), nil, opts)
}

func (s *InboxService) Create(ctx context.Context, params CreateInboxParams, opts ...RequestOption) (*Inbox, error) {
	return call[Inbox](ctx, s.client, http.MethodPost, "/v1/inboxes", params, opts)
}

func (s *InboxService) Get(ctx context.Context, inboxID string, opts ...RequestOption) (*Inbox, error) {
	return call[Inbox](ctx, s.client, http.MethodGet, buildPath("inboxes", inboxID), nil, opts)
}

func (s *InboxService) Update(ctx context.Context, inboxID string, params UpdateInboxParams, opts ...RequestOption) (*Inbox, error) {
	return call[Inbox](ctx, s.client, http.MethodPatch, buildPath("inboxes", inboxID), params, opts)
}

func (s *InboxService) Delete(ctx context.Context, inboxID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodDelete, buildPath("inboxes", inboxID), nil, opts)
}

func (s *InboxService) SendTest(ctx context.Context, inboxID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodPost, buildPath("inboxes", inboxID, "test"), nil, opts)
}

func (s *InboxService) ResendForwardingLink(ctx context.Context, inboxID string, opts ...RequestOption) (*Inbox, error) {
	path := buildPath("inboxes", inboxID, "forwarding", "resend")

	return call[Inbox](ctx, s.client, http.MethodPost, path, nil, opts)
}

func (s *InboxService) Stats(ctx context.Context, params InboundStatsParams, opts ...RequestOption) (*InboundStats, error) {
	query := url.Values{}
	setQuery(query, "from", params.From)
	setQuery(query, "to", params.To)
	setQuery(query, "tz", params.TimeZone)
	setQuery(query, "inbox_id", params.InboxID)
	if params.Compare {
		query.Set("compare", "true")
	}

	return call[InboundStats](ctx, s.client, http.MethodGet, withQuery("/v1/inbound/stats", query), nil, opts)
}
