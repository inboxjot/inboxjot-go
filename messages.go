package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type MessageStatus string

const (
	MessageStored    MessageStatus = "stored"
	MessageDelivered MessageStatus = "delivered"
	MessageRetrying  MessageStatus = "retrying"
	MessageFailed    MessageStatus = "failed"
	MessageHeld      MessageStatus = "held"
	MessageRejected  MessageStatus = "rejected"
	MessagePaused    MessageStatus = "paused"
	MessageWaiting   MessageStatus = "waiting"
)

type ListMessagesParams struct {
	Status    []MessageStatus
	InboxID   string
	Search    string
	Tag       string
	Direction string // "asc" or "desc"
	After     string
	Before    string
	PerPage   int
}

type UpdateMessageParams struct {
	AddTags    []string `json:"add_tags,omitempty"`
	RemoveTags []string `json:"remove_tags,omitempty"`
}

type ReplyMessageParams struct {
	From     string `json:"from"`
	Text     string `json:"text,omitempty"`
	HTML     string `json:"html,omitempty"`
	ReplyAll bool   `json:"reply_all,omitempty"`
}

type MessageTagsParams struct {
	Search string
}

type MessageNoteParams struct {
	Body string `json:"body"`
}

type MessageSender struct {
	Email string  `json:"email"`
	Name  *string `json:"name"`
}

type Message struct {
	ID              string        `json:"id"`
	InboxID         *string       `json:"inbox_id"`
	InboxName       *string       `json:"inbox_name"`
	Recipient       string        `json:"recipient"`
	From            MessageSender `json:"from"`
	Subject         string        `json:"subject"`
	Preview         string        `json:"preview"`
	Status          MessageStatus `json:"status"`
	StatusReason    *string       `json:"status_reason"`
	Tags            []string      `json:"tags"`
	ThreadID        *string       `json:"thread_id"`
	AttachmentCount int           `json:"attachment_count"`
	Size            int           `json:"size"`
	ReceivedAt      time.Time     `json:"received_at"`
}

type MessagePage struct {
	Data       []Message `json:"data"`
	NextCursor *string   `json:"next_cursor"`
	PrevCursor *string   `json:"prev_cursor"`
	Total      int64     `json:"total"`
}

type MessageHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type MessageAuthentication struct {
	SPF   *string `json:"spf"`
	DKIM  *string `json:"dkim"`
	DMARC *string `json:"dmarc"`
}

type MessageAttachment struct {
	ID          string  `json:"id"`
	Filename    string  `json:"filename"`
	ContentType string  `json:"content_type"`
	Size        int     `json:"size"`
	ContentID   *string `json:"content_id"`
	Disposition *string `json:"disposition"`
	Blocked     bool    `json:"blocked"`
}

type MessageDelivery struct {
	EndpointID     string     `json:"endpoint_id"`
	EndpointName   *string    `json:"endpoint_name"`
	URL            *string    `json:"url"`
	Status         string     `json:"status"`
	ResponseStatus *int       `json:"response_status"`
	DurationMs     *int       `json:"duration_ms"`
	Attempts       int        `json:"attempts"`
	NextAttemptAt  *time.Time `json:"next_attempt_at"`
	LastAttemptAt  *time.Time `json:"last_attempt_at"`
}

type MessageForward struct {
	EmailID string     `json:"email_id"`
	To      *string    `json:"to"`
	SentAt  *time.Time `json:"sent_at"`
}

type MessageDetail struct {
	Message
	To             []string              `json:"to"`
	Cc             []string              `json:"cc"`
	ReplyTo        []string              `json:"reply_to"`
	MessageID      *string               `json:"message_id"`
	InReplyTo      *string               `json:"in_reply_to"`
	References     []string              `json:"references"`
	Text           *string               `json:"text"`
	HTML           *string               `json:"html"`
	ReplyText      *string               `json:"reply_text"`
	Headers        []MessageHeader       `json:"headers"`
	Authentication MessageAuthentication `json:"authentication"`
	Spam           *string               `json:"spam"`
	Virus          *string               `json:"virus"`
	Attachments    []MessageAttachment   `json:"attachments"`
	Deliveries     []MessageDelivery     `json:"deliveries"`
	Forward        *MessageForward       `json:"forward"`
	PreviousID     *string               `json:"previous_id"`
	NextID         *string               `json:"next_id"`
}

type TimelineEvent struct {
	Kind        string    `json:"kind"`
	At          time.Time `json:"at"`
	MessageID   *string   `json:"message_id"`
	EmailID     *string   `json:"email_id"`
	Name        *string   `json:"name"`
	Address     *string   `json:"address"`
	Recipient   *string   `json:"recipient"`
	Text        *string   `json:"text"`
	Attachments []string  `json:"attachments"`
	Status      *string   `json:"status"`
	Source      *string   `json:"source"`
}

type MessageTimeline struct {
	Data []TimelineEvent `json:"data"`
}

type MessageTagList struct {
	Data []string `json:"data"`
}

type NoteAuthor struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type NoteAPIKey struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type MessageNote struct {
	ID        string      `json:"id"`
	Body      string      `json:"body"`
	Author    *NoteAuthor `json:"author"`
	APIKey    *NoteAPIKey `json:"api_key"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type MessageNotePage struct {
	Data       []MessageNote `json:"data"`
	NextCursor *string       `json:"next_cursor"`
	PrevCursor *string       `json:"prev_cursor"`
	Total      int64         `json:"total"`
}

type DownloadLink struct {
	URL string
}

type MessageService struct {
	client *Client
}

func (s *MessageService) List(ctx context.Context, params ListMessagesParams, opts ...RequestOption) (*MessagePage, error) {
	query := url.Values{}
	setStatuses(query, params.Status)
	setQuery(query, "inbox_id", params.InboxID)
	setQuery(query, "search", params.Search)
	setQuery(query, "tag", params.Tag)
	setQuery(query, "direction", params.Direction)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[MessagePage](ctx, s.client, http.MethodGet, withQuery("/v1/messages", query), nil, opts)
}

func (s *MessageService) Get(ctx context.Context, messageID string, opts ...RequestOption) (*MessageDetail, error) {
	return call[MessageDetail](ctx, s.client, http.MethodGet, buildPath("messages", messageID), nil, opts)
}

func (s *MessageService) Update(ctx context.Context, messageID string, params UpdateMessageParams, opts ...RequestOption) (*MessageDetail, error) {
	return call[MessageDetail](ctx, s.client, http.MethodPatch, buildPath("messages", messageID), params, opts)
}

func (s *MessageService) Release(ctx context.Context, messageID string, opts ...RequestOption) (*MessageDetail, error) {
	return call[MessageDetail](ctx, s.client, http.MethodPost, buildPath("messages", messageID, "release"), nil, opts)
}

func (s *MessageService) Retry(ctx context.Context, messageID string, opts ...RequestOption) (*MessageDetail, error) {
	return call[MessageDetail](ctx, s.client, http.MethodPost, buildPath("messages", messageID, "retry"), nil, opts)
}

func (s *MessageService) Reply(ctx context.Context, messageID string, params ReplyMessageParams, opts ...RequestOption) (*SendEmailResponse, error) {
	return call[SendEmailResponse](ctx, s.client, http.MethodPost, buildPath("messages", messageID, "reply"), params, opts)
}

func (s *MessageService) Timeline(ctx context.Context, messageID string, opts ...RequestOption) (*MessageTimeline, error) {
	return call[MessageTimeline](ctx, s.client, http.MethodGet, buildPath("messages", messageID, "timeline"), nil, opts)
}

func (s *MessageService) Tags(ctx context.Context, params MessageTagsParams, opts ...RequestOption) (*MessageTagList, error) {
	query := url.Values{}
	setQuery(query, "search", params.Search)

	return call[MessageTagList](ctx, s.client, http.MethodGet, withQuery("/v1/messages/tags", query), nil, opts)
}

func (s *MessageService) GetRaw(ctx context.Context, messageID string, opts ...RequestOption) (*DownloadLink, error) {
	return call[DownloadLink](ctx, s.client, http.MethodGet, buildPath("messages", messageID, "raw"), nil, opts)
}

func (s *MessageService) GetAttachment(ctx context.Context, messageID, attachmentID string, opts ...RequestOption) (*DownloadLink, error) {
	path := buildPath("messages", messageID, "attachments", attachmentID)

	return call[DownloadLink](ctx, s.client, http.MethodGet, path, nil, opts)
}

func (s *MessageService) ListNotes(ctx context.Context, messageID string, params PageParams, opts ...RequestOption) (*MessageNotePage, error) {
	query := url.Values{}
	setPage(query, params.After, params.Before, params.PerPage)

	return call[MessageNotePage](ctx, s.client, http.MethodGet, withQuery(buildPath("messages", messageID, "notes"), query), nil, opts)
}

func (s *MessageService) CreateNote(ctx context.Context, messageID string, params MessageNoteParams, opts ...RequestOption) (*MessageNote, error) {
	return call[MessageNote](ctx, s.client, http.MethodPost, buildPath("messages", messageID, "notes"), params, opts)
}

func (s *MessageService) UpdateNote(ctx context.Context, messageID, noteID string, params MessageNoteParams, opts ...RequestOption) (*MessageNote, error) {
	return call[MessageNote](ctx, s.client, http.MethodPatch, buildPath("messages", messageID, "notes", noteID), params, opts)
}

func (s *MessageService) DeleteNote(ctx context.Context, messageID, noteID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodDelete, buildPath("messages", messageID, "notes", noteID), nil, opts)
}
