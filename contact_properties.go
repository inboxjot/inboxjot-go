package inboxjot

import (
	"context"
	"net/http"
	"time"
)

type ContactPropertyType string

const (
	PropertyText    ContactPropertyType = "text"
	PropertyNumber  ContactPropertyType = "number"
	PropertyBoolean ContactPropertyType = "boolean"
	PropertyDate    ContactPropertyType = "date"
	PropertyChoice  ContactPropertyType = "choice"
)

type ContactProperty struct {
	ID          string              `json:"id"`
	WorkspaceID string              `json:"workspace_id"`
	Key         string              `json:"key"`
	Label       string              `json:"label"`
	Type        ContactPropertyType `json:"type"`
	Options     []string            `json:"options"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

type ContactPropertyService struct {
	client *Client
}

func (s *ContactPropertyService) List(ctx context.Context, opts ...RequestOption) ([]ContactProperty, error) {
	return callList[ContactProperty](ctx, s.client, http.MethodGet, "/v1/contact-properties", opts)
}
