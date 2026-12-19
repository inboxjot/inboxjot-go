package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ListWebhookDeliveriesParams struct {
	EndpointID []string
	EventType  []string
	Outcome    string // "succeeded", "retrying" or "failed"
	Query      string
	Direction  string // "asc" or "desc"
	After      string
	Before     string
	PerPage    int
}

type WebhookDeliveryListItem struct {
	WebhookDelivery
	EndpointName *string `json:"endpoint_name"`
}

type WebhookDeliveryPage struct {
	Data       []WebhookDeliveryListItem `json:"data"`
	NextCursor *string                   `json:"next_cursor"`
	PrevCursor *string                   `json:"prev_cursor"`
}

type WebhookDeliveryHeaders struct {
	ContentType      string `json:"Content-Type"`
	UserAgent        string `json:"User-Agent"`
	WebhookID        string `json:"webhook-id"`
	WebhookTimestamp string `json:"webhook-timestamp"`
	WebhookSignature string `json:"webhook-signature"`
}

type WebhookDeliveryAttempt struct {
	Attempt      int       `json:"attempt"`
	Status       int       `json:"status"`
	DurationMs   int       `json:"duration_ms"`
	Error        string    `json:"error"`
	ResponseBody string    `json:"response_body"`
	AttemptedAt  time.Time `json:"attempted_at"`
}

type WebhookDeliveryDetail struct {
	DeliveryID    string                   `json:"delivery_id"`
	EventID       string                   `json:"event_id"`
	EventType     string                   `json:"event_type"`
	EmailID       string                   `json:"email_id"`
	EndpointID    string                   `json:"endpoint_id"`
	EndpointName  *string                  `json:"endpoint_name"`
	EndpointURL   *string                  `json:"endpoint_url"`
	Payload       string                   `json:"payload"`
	CreatedAt     time.Time                `json:"created_at"`
	NextAttemptAt *time.Time               `json:"next_attempt_at"`
	Headers       WebhookDeliveryHeaders   `json:"headers"`
	Attempts      []WebhookDeliveryAttempt `json:"attempts"`
}

type WebhookDeliveryService struct {
	client *Client
}

func (s *WebhookDeliveryService) List(ctx context.Context, params ListWebhookDeliveriesParams, opts ...RequestOption) (*WebhookDeliveryPage, error) {
	query := url.Values{}
	setQuery(query, "endpoint_id", strings.Join(params.EndpointID, ","))
	setQuery(query, "event_type", strings.Join(params.EventType, ","))
	setQuery(query, "outcome", params.Outcome)
	setQuery(query, "query", params.Query)
	setQuery(query, "direction", params.Direction)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[WebhookDeliveryPage](ctx, s.client, http.MethodGet, withQuery("/v1/webhook-deliveries", query), nil, opts)
}

func (s *WebhookDeliveryService) Get(ctx context.Context, deliveryID string, opts ...RequestOption) (*WebhookDeliveryDetail, error) {
	return call[WebhookDeliveryDetail](ctx, s.client, http.MethodGet, buildPath("webhook-deliveries", deliveryID), nil, opts)
}

func (s *WebhookDeliveryService) Replay(ctx context.Context, deliveryID string, opts ...RequestOption) (*QueuedWebhookDelivery, error) {
	return call[QueuedWebhookDelivery](ctx, s.client, http.MethodPost, buildPath("webhook-deliveries", deliveryID, "replay"), nil, opts)
}
