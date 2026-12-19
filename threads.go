package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type ThreadMessageKind string

const (
	ThreadMessageReceived ThreadMessageKind = "received"
	ThreadMessageSent     ThreadMessageKind = "sent"
)

type ListThreadsParams struct {
	InboxID string
	After   string
	Before  string
	PerPage int
}

type Thread struct {
	ID            string    `json:"id"`
	InboxID       *string   `json:"inbox_id"`
	Subject       string    `json:"subject"`
	MessageCount  int       `json:"message_count"`
	LastMessageAt time.Time `json:"last_message_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type ThreadPage struct {
	Data       []Thread `json:"data"`
	NextCursor *string  `json:"next_cursor"`
	PrevCursor *string  `json:"prev_cursor"`
	Total      int64    `json:"total"`
}

type ThreadMessage struct {
	Kind    ThreadMessageKind `json:"kind"`
	ID      string            `json:"id"`
	From    MessageSender     `json:"from"`
	To      []string          `json:"to"`
	Subject string            `json:"subject"`
	Text    *string           `json:"text"`
	Status  string            `json:"status"`
	At      time.Time         `json:"at"`
}

type ThreadDetail struct {
	Thread
	Messages []ThreadMessage `json:"messages"`
}

type ThreadService struct {
	client *Client
}

func (s *ThreadService) List(ctx context.Context, params ListThreadsParams, opts ...RequestOption) (*ThreadPage, error) {
	query := url.Values{}
	setQuery(query, "inbox_id", params.InboxID)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[ThreadPage](ctx, s.client, http.MethodGet, withQuery("/v1/threads", query), nil, opts)
}

func (s *ThreadService) Get(ctx context.Context, threadID string, opts ...RequestOption) (*ThreadDetail, error) {
	return call[ThreadDetail](ctx, s.client, http.MethodGet, buildPath("threads", threadID), nil, opts)
}
