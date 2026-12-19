package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type APIKeyStatus string

const (
	APIKeyActive   APIKeyStatus = "active"
	APIKeyInactive APIKeyStatus = "inactive"
)

type APIKeyPermission string

const (
	PermissionFull     APIKeyPermission = "full"
	PermissionSending  APIKeyPermission = "sending"
	PermissionTracking APIKeyPermission = "tracking"
	PermissionCustom   APIKeyPermission = "custom"
)

type APIKeyScope string

const (
	ScopeEmailsRead       APIKeyScope = "emails:read"
	ScopeEmailsWrite      APIKeyScope = "emails:write"
	ScopeInboundRead      APIKeyScope = "inbound:read"
	ScopeInboundWrite     APIKeyScope = "inbound:write"
	ScopeContactsRead     APIKeyScope = "contacts:read"
	ScopeContactsWrite    APIKeyScope = "contacts:write"
	ScopeCampaignsRead    APIKeyScope = "campaigns:read"
	ScopeCampaignsWrite   APIKeyScope = "campaigns:write"
	ScopeAutomationsRead  APIKeyScope = "automations:read"
	ScopeAutomationsWrite APIKeyScope = "automations:write"
	ScopeTemplatesRead    APIKeyScope = "templates:read"
	ScopeTemplatesWrite   APIKeyScope = "templates:write"
	ScopeDomainsRead      APIKeyScope = "domains:read"
	ScopeDomainsWrite     APIKeyScope = "domains:write"
	ScopeWebhooksRead     APIKeyScope = "webhooks:read"
	ScopeWebhooksWrite    APIKeyScope = "webhooks:write"
	ScopeSettingsRead     APIKeyScope = "settings:read"
	ScopeSettingsWrite    APIKeyScope = "settings:write"
	ScopeAPIKeysRead      APIKeyScope = "api_keys:read"
	ScopeAPIKeysWrite     APIKeyScope = "api_keys:write"
)

type ListAPIKeysParams struct {
	Query   string
	After   string
	Before  string
	PerPage int
}

type APIKeyListItem struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Prefix     string           `json:"prefix"`
	ShortToken string           `json:"short_token"`
	CreatedAt  time.Time        `json:"created_at"`
	LastUsedAt *time.Time       `json:"last_used_at"`
	Status     APIKeyStatus     `json:"status"`
	Permission APIKeyPermission `json:"permission"`
	Scopes     []APIKeyScope    `json:"scopes"`
	DomainID   *string          `json:"domain_id"`
	DomainName *string          `json:"domain_name"`
	ExpiresAt  *time.Time       `json:"expires_at"`
}

type APIKeyPage struct {
	Data       []APIKeyListItem `json:"data"`
	NextCursor *string          `json:"next_cursor"`
	PrevCursor *string          `json:"prev_cursor"`
	Total      int64            `json:"total"`
}

type APIKeyRecentEmail struct {
	ID        string      `json:"id"`
	To        []string    `json:"to"`
	Subject   string      `json:"subject"`
	Status    EmailStatus `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
}

type APIKeyRecentRequest struct {
	RequestID  string    `json:"request_id"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Status     int       `json:"status"`
	DurationMs int       `json:"duration_ms"`
	IPAddress  string    `json:"ip_address"`
	OccurredAt time.Time `json:"occurred_at"`
}

type APIKeyDetail struct {
	ID                  string                `json:"id"`
	Name                string                `json:"name"`
	Prefix              string                `json:"prefix"`
	ShortToken          string                `json:"short_token"`
	CreatedAt           time.Time             `json:"created_at"`
	LastUsedAt          *time.Time            `json:"last_used_at"`
	Status              APIKeyStatus          `json:"status"`
	Permission          APIKeyPermission      `json:"permission"`
	Scopes              []APIKeyScope         `json:"scopes"`
	DomainID            *string               `json:"domain_id"`
	IPAllowlist         []string              `json:"ip_allowlist"`
	AllowedEvents       []string              `json:"allowed_events"`
	ExpiresAt           *time.Time            `json:"expires_at"`
	CreatorName         *string               `json:"creator_name"`
	PreviousShortToken  *string               `json:"previous_short_token"`
	PreviousExpiresAt   *time.Time            `json:"previous_expires_at"`
	DomainName          *string               `json:"domain_name"`
	SentLast30Days      int                   `json:"sent_last_30_days"`
	DeliveredLast30Days int                   `json:"delivered_last_30_days"`
	BouncedLast30Days   int                   `json:"bounced_last_30_days"`
	RequestsLast30Days  int64                 `json:"requests_last_30_days"`
	ErrorsLast30Days    int64                 `json:"errors_last_30_days"`
	RequestsPerSecond   int                   `json:"requests_per_second"`
	RecentEmails        []APIKeyRecentEmail   `json:"recent_emails"`
	RecentRequests      []APIKeyRecentRequest `json:"recent_requests"`
}

type APIKeyService struct {
	client *Client
}

func (s *APIKeyService) List(ctx context.Context, params ListAPIKeysParams, opts ...RequestOption) (*APIKeyPage, error) {
	query := url.Values{}
	setQuery(query, "query", params.Query)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[APIKeyPage](ctx, s.client, http.MethodGet, withQuery("/v1/api-keys", query), nil, opts)
}

func (s *APIKeyService) Get(ctx context.Context, keyID string, opts ...RequestOption) (*APIKeyDetail, error) {
	return call[APIKeyDetail](ctx, s.client, http.MethodGet, buildPath("api-keys", keyID), nil, opts)
}
