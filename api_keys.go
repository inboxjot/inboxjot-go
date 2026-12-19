package inboxjot

import (
	"context"
	"errors"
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

type CreateAPIKeyParams struct {
	Name          string           `json:"name"`
	Permission    APIKeyPermission `json:"permission,omitempty"`
	Scopes        []APIKeyScope    `json:"scopes,omitempty"`
	AllowedEvents []string         `json:"allowed_events,omitempty"`
	DomainID      string           `json:"domain_id,omitempty"`
	ExpiresIn     string           `json:"expires_in,omitempty"`
	IPAllowlist   []string         `json:"ip_allowlist,omitempty"`
}

type RollAPIKeyParams struct {
	OldKeyExpiresIn string `json:"old_key_expires_in,omitempty"`
}

type CreatedAPIKey struct {
	ID                 string           `json:"id"`
	WorkspaceID        string           `json:"workspace_id"`
	CreatorID          string           `json:"creator_id"`
	Name               string           `json:"name"`
	Prefix             string           `json:"prefix"`
	ShortToken         string           `json:"short_token"`
	LongToken          string           `json:"long_token"`
	Status             APIKeyStatus     `json:"status"`
	Permission         APIKeyPermission `json:"permission"`
	Scopes             []APIKeyScope    `json:"scopes"`
	DomainID           *string          `json:"domain_id"`
	IPAllowlist        []string         `json:"ip_allowlist"`
	AllowedEvents      []string         `json:"allowed_events"`
	SigningSecret      *string          `json:"signing_secret"`
	ExpiresAt          *time.Time       `json:"expires_at"`
	PreviousShortToken *string          `json:"previous_short_token"`
	PreviousLongToken  *string          `json:"previous_long_token"`
	PreviousExpiresAt  *time.Time       `json:"previous_expires_at"`
	LastUsedAt         *time.Time       `json:"last_used_at"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

type RolledAPIKey struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	Prefix            string     `json:"prefix"`
	ShortToken        string     `json:"short_token"`
	LongToken         string     `json:"long_token"`
	PreviousExpiresAt *time.Time `json:"previous_expires_at"`
	SigningSecret     *string    `json:"signing_secret"`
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

func (s *APIKeyService) Create(ctx context.Context, params CreateAPIKeyParams, opts ...RequestOption) (*CreatedAPIKey, error) {
	if hasIdempotencyKey(opts) {
		return nil, errors.New("inboxjot: API key creation does not support an idempotency key")
	}

	return call[CreatedAPIKey](ctx, s.client, http.MethodPost, "/v1/api-keys", params, opts)
}

func (s *APIKeyService) Get(ctx context.Context, keyID string, opts ...RequestOption) (*APIKeyDetail, error) {
	return call[APIKeyDetail](ctx, s.client, http.MethodGet, buildPath("api-keys", keyID), nil, opts)
}

func (s *APIKeyService) Roll(ctx context.Context, keyID string, params RollAPIKeyParams, opts ...RequestOption) (*RolledAPIKey, error) {
	if hasIdempotencyKey(opts) {
		return nil, errors.New("inboxjot: API key rolls do not support an idempotency key")
	}

	return call[RolledAPIKey](ctx, s.client, http.MethodPost, buildPath("api-keys", keyID, "roll"), params, opts)
}

func (s *APIKeyService) Delete(ctx context.Context, keyID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodDelete, buildPath("api-keys", keyID), nil, opts)
}
