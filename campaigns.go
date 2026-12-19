package inboxjot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

type CampaignStatus string

const (
	CampaignDraft     CampaignStatus = "draft"
	CampaignScheduled CampaignStatus = "scheduled"
	CampaignSending   CampaignStatus = "sending"
	CampaignPaused    CampaignStatus = "paused"
	CampaignFailed    CampaignStatus = "failed"
	CampaignSent      CampaignStatus = "sent"
	CampaignCanceled  CampaignStatus = "canceled"
)

type CampaignPauseReason string

const (
	PauseManual           CampaignPauseReason = "manual"
	PauseDailyLimit       CampaignPauseReason = "daily_limit"
	PauseGradual          CampaignPauseReason = "gradual"
	PauseBounceRate       CampaignPauseReason = "bounce_rate"
	PauseComplaintRate    CampaignPauseReason = "complaint_rate"
	PauseSendingPaused    CampaignPauseReason = "sending_paused"
	PauseDomainUnverified CampaignPauseReason = "domain_unverified"
	PauseNoPlan           CampaignPauseReason = "no_plan"
	PausePlanLimit        CampaignPauseReason = "plan_limit"
)

// ABTestVariantParams holds the changes to Variant B of a campaign.
type ABTestVariantParams struct {
	Subject   Nullable[string] `json:"subject,omitzero"`
	Preheader Nullable[string] `json:"preheader,omitzero"`
	Editor    EmailEditor      `json:"editor,omitempty"`
	HTML      Nullable[string] `json:"html,omitzero"`
	Text      Nullable[string] `json:"text,omitzero"`
	Content   map[string]any   `json:"content,omitempty"`
}

type ABTestParams struct {
	Mode        ABTestMode           `json:"mode,omitempty"`
	TestPercent int                  `json:"test_percent,omitempty"`
	TestMinutes int                  `json:"test_minutes,omitempty"`
	B           *ABTestVariantParams `json:"b,omitempty"`
}

// UTMParams holds the UTM values. A value you leave out keeps its default.
type UTMParams struct {
	Source   string `json:"source,omitempty"`
	Medium   string `json:"medium,omitempty"`
	Campaign string `json:"campaign,omitempty"`
}

type CampaignParams struct {
	Name      Nullable[string] `json:"name,omitzero"`
	From      Nullable[string] `json:"from,omitzero"`
	ReplyTo   Nullable[string] `json:"reply_to,omitzero"`
	Subject   Nullable[string] `json:"subject,omitzero"`
	Preheader Nullable[string] `json:"preheader,omitzero"`
	// Editor EmailEditorHTML keeps HTML as written. Without it, a new campaign uses the visual editor and a change keeps the current one.
	Editor EmailEditor      `json:"editor,omitempty"`
	HTML   Nullable[string] `json:"html,omitzero"`
	// Text is the plain text part of an HTML campaign. Null[string]() makes it from the HTML.
	Text              Nullable[string] `json:"text,omitzero"`
	Content           map[string]any   `json:"content,omitempty"`
	TemplateID        Nullable[string] `json:"template_id,omitzero"`
	IncludeSegmentIDs []string         `json:"include_segment_ids,omitzero"`
	ExcludeSegmentIDs []string         `json:"exclude_segment_ids,omitzero"`
	TopicID           Nullable[string] `json:"topic_id,omitzero"`
	// ABTest adds or changes Variant B and its test. Null[ABTestParams]() removes them.
	ABTest Nullable[ABTestParams] `json:"ab_test,omitzero"`
	// UTM turns the UTM parameters on or changes them. Null[UTMParams]() turns them off.
	UTM Nullable[UTMParams] `json:"utm,omitzero"`
}

type ListCampaignsParams struct {
	Query     string
	Status    []CampaignStatus
	Sort      string // "sent" or "name"
	Direction string // "asc" or "desc"
	After     string
	Before    string
	PerPage   int
}

type GradualGrowth string

const (
	GrowthFixed GradualGrowth = "fixed"
	Growth125   GradualGrowth = "1.25x"
	Growth150   GradualGrowth = "1.5x"
	Growth175   GradualGrowth = "1.75x"
	Growth200   GradualGrowth = "2x"
)

// GradualSendParams sends to more of the audience each day. FirstDay is how many contacts get it on the first day.
type GradualSendParams struct {
	FirstDay int           `json:"first_day"`
	Growth   GradualGrowth `json:"growth"`
}

// SendABTestParams changes the A/B test settings of a campaign with Variant B.
type SendABTestParams struct {
	Mode        ABTestMode `json:"mode,omitempty"`
	TestPercent int        `json:"test_percent,omitempty"`
	TestMinutes int        `json:"test_minutes,omitempty"`
}

type SendCampaignParams struct {
	ScheduledAt time.Time
	// LocalScheduledAt is a local time without an offset, such as "2026-10-22T09:00", for a send
	// in each contact's time zone. It goes out as scheduled_at and wins over ScheduledAt.
	LocalScheduledAt string
	// SendInContactTimeZone sends at LocalScheduledAt in each contact's own time zone. It needs TimeZone.
	SendInContactTimeZone bool
	// TimeZone is your time zone, such as "America/New_York", for contacts with no time zone.
	TimeZone string
	Gradual  *GradualSendParams
	ABTest   *SendABTestParams
}

func (p SendCampaignParams) MarshalJSON() ([]byte, error) {
	var scheduledAt any
	if !p.ScheduledAt.IsZero() {
		scheduledAt = p.ScheduledAt
	}
	if p.LocalScheduledAt != "" {
		scheduledAt = p.LocalScheduledAt
	}

	return json.Marshal(struct {
		ScheduledAt           any                `json:"scheduled_at,omitempty"`
		SendInContactTimeZone bool               `json:"send_in_contact_time_zone,omitempty"`
		TimeZone              string             `json:"time_zone,omitempty"`
		Gradual               *GradualSendParams `json:"gradual,omitempty"`
		ABTest                *SendABTestParams  `json:"ab_test,omitempty"`
	}{scheduledAt, p.SendInContactTimeZone, p.TimeZone, p.Gradual, p.ABTest})
}

type CampaignVariant string

const (
	VariantA CampaignVariant = "a"
	VariantB CampaignVariant = "b"
)

type SendTestCampaignParams struct {
	To      []string        `json:"to"`
	Variant CampaignVariant `json:"variant,omitempty"`
}

type PickABTestWinnerParams struct {
	Variant CampaignVariant `json:"variant"`
}

type ABTestMode string

const (
	ABTestSplit  ABTestMode = "split"
	ABTestWinner ABTestMode = "winner"
)

type ABTestVariantReport struct {
	Sent      int64   `json:"sent"`
	Delivered int64   `json:"delivered"`
	Opened    int64   `json:"opened"`
	Clicked   int64   `json:"clicked"`
	Subject   string  `json:"subject"`
	Preheader string  `json:"preheader"`
	HTML      *string `json:"html"`
}

type ABTestReport struct {
	Mode          ABTestMode          `json:"mode"`
	TestPercent   int                 `json:"test_percent"`
	TestMinutes   int                 `json:"test_minutes"`
	EndsAt        *time.Time          `json:"ends_at"`
	Winner        *CampaignVariant    `json:"winner"`
	IsSignificant bool                `json:"is_significant"`
	A             ABTestVariantReport `json:"a"`
	B             ABTestVariantReport `json:"b"`
}

// ABTestVariant is Variant B of a campaign.
type ABTestVariant struct {
	Subject   string      `json:"subject"`
	Preheader string      `json:"preheader"`
	Editor    EmailEditor `json:"editor"`
	HTML      *string     `json:"html"`
	Text      *string     `json:"text"`
	TextMode  TextMode    `json:"text_mode"`
}

type ABTest struct {
	Mode        ABTestMode    `json:"mode"`
	TestPercent int           `json:"test_percent"`
	TestMinutes int           `json:"test_minutes"`
	B           ABTestVariant `json:"b"`
}

type GradualSend struct {
	FirstDay      int           `json:"first_day"`
	Growth        GradualGrowth `json:"growth"`
	RestartOffset int           `json:"restart_offset"`
}

type UTM struct {
	Source   string `json:"source"`
	Medium   string `json:"medium"`
	Campaign string `json:"campaign"`
}

type Named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Campaign struct {
	ID                    string               `json:"id"`
	Name                  string               `json:"name"`
	Status                CampaignStatus       `json:"status"`
	From                  string               `json:"from"`
	ReplyTo               *string              `json:"reply_to"`
	Subject               string               `json:"subject"`
	Preheader             string               `json:"preheader"`
	Editor                EmailEditor          `json:"editor"`
	HTML                  *string              `json:"html"`
	Text                  *string              `json:"text"`
	TextMode              TextMode             `json:"text_mode"`
	TemplateID            *string              `json:"template_id"`
	Template              *Named               `json:"template"`
	IncludeSegmentIDs     []string             `json:"include_segment_ids"`
	IncludeSegments       []Named              `json:"include_segments"`
	ExcludeSegmentIDs     []string             `json:"exclude_segment_ids"`
	ExcludeSegments       []Named              `json:"exclude_segments"`
	TopicID               string               `json:"topic_id"`
	Topic                 *Named               `json:"topic"`
	AudienceCount         *int                 `json:"audience_count"`
	QueuedCount           int                  `json:"queued_count"`
	SkippedCount          int                  `json:"skipped_count"`
	PausedReason          *CampaignPauseReason `json:"paused_reason"`
	FailureReason         *string              `json:"failure_reason"`
	ScheduledAt           *time.Time           `json:"scheduled_at"`
	StartedAt             *time.Time           `json:"started_at"`
	CompletedAt           *time.Time           `json:"completed_at"`
	SendInContactTimeZone bool                 `json:"send_in_contact_time_zone"`
	// LocalSendAt is a local time without an offset, such as "2026-10-22T09:00".
	LocalSendAt *string          `json:"local_send_at"`
	TimeZone    *string          `json:"time_zone"`
	ABTest      *ABTest          `json:"ab_test"`
	ABWinner    *CampaignVariant `json:"ab_winner"`
	Gradual     *GradualSend     `json:"gradual"`
	UTM         *UTM             `json:"utm"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type CampaignSummary struct {
	Delivered int `json:"delivered"`
	Opened    int `json:"opened"`
	Clicked   int `json:"clicked"`
}

type CampaignListItem struct {
	ID              string               `json:"id"`
	Name            string               `json:"name"`
	Status          CampaignStatus       `json:"status"`
	Subject         string               `json:"subject"`
	IncludeSegments []Named              `json:"include_segments"`
	ExcludeSegments []Named              `json:"exclude_segments"`
	Topic           *Named               `json:"topic"`
	AudienceCount   *int                 `json:"audience_count"`
	QueuedCount     int                  `json:"queued_count"`
	SkippedCount    int                  `json:"skipped_count"`
	PausedReason    *CampaignPauseReason `json:"paused_reason"`
	ScheduledAt     *time.Time           `json:"scheduled_at"`
	StartedAt       *time.Time           `json:"started_at"`
	CompletedAt     *time.Time           `json:"completed_at"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
	Stats           *CampaignSummary     `json:"stats"`
}

type CampaignPage struct {
	Data       []CampaignListItem `json:"data"`
	NextCursor *string            `json:"next_cursor"`
	PrevCursor *string            `json:"prev_cursor"`
}

type QueuedIDs struct {
	IDs []string `json:"ids"`
}

type CampaignService struct {
	client *Client
}

func (s *CampaignService) List(ctx context.Context, params ListCampaignsParams, opts ...RequestOption) (*CampaignPage, error) {
	query := url.Values{}
	setQuery(query, "query", params.Query)
	setStatuses(query, params.Status)
	setQuery(query, "sort", params.Sort)
	setQuery(query, "direction", params.Direction)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[CampaignPage](ctx, s.client, http.MethodGet, withQuery("/v1/campaigns", query), nil, opts)
}

func (s *CampaignService) Create(ctx context.Context, params CampaignParams, opts ...RequestOption) (*Campaign, error) {
	return call[Campaign](ctx, s.client, http.MethodPost, "/v1/campaigns", params, opts)
}

func (s *CampaignService) Get(ctx context.Context, campaignID string, opts ...RequestOption) (*Campaign, error) {
	return call[Campaign](ctx, s.client, http.MethodGet, buildPath("campaigns", campaignID), nil, opts)
}

func (s *CampaignService) Update(ctx context.Context, campaignID string, params CampaignParams, opts ...RequestOption) (*Campaign, error) {
	return call[Campaign](ctx, s.client, http.MethodPatch, buildPath("campaigns", campaignID), params, opts)
}

func (s *CampaignService) Delete(ctx context.Context, campaignID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodDelete, buildPath("campaigns", campaignID), nil, opts)
}

func (s *CampaignService) Send(ctx context.Context, campaignID string, params SendCampaignParams, opts ...RequestOption) (*Campaign, error) {
	return call[Campaign](ctx, s.client, http.MethodPost, buildPath("campaigns", campaignID, "send"), params, opts)
}

func (s *CampaignService) Cancel(ctx context.Context, campaignID string, opts ...RequestOption) (*Campaign, error) {
	return call[Campaign](ctx, s.client, http.MethodPost, buildPath("campaigns", campaignID, "cancel"), nil, opts)
}

func (s *CampaignService) Pause(ctx context.Context, campaignID string, opts ...RequestOption) (*Campaign, error) {
	return call[Campaign](ctx, s.client, http.MethodPost, buildPath("campaigns", campaignID, "pause"), nil, opts)
}

func (s *CampaignService) Resume(ctx context.Context, campaignID string, opts ...RequestOption) (*Campaign, error) {
	return call[Campaign](ctx, s.client, http.MethodPost, buildPath("campaigns", campaignID, "resume"), nil, opts)
}

func (s *CampaignService) GetABTest(ctx context.Context, campaignID string, opts ...RequestOption) (*ABTestReport, error) {
	return call[ABTestReport](ctx, s.client, http.MethodGet, buildPath("campaigns", campaignID, "ab-test"), nil, opts)
}

func (s *CampaignService) PickABTestWinner(ctx context.Context, campaignID string, params PickABTestWinnerParams, opts ...RequestOption) (*Campaign, error) {
	path := buildPath("campaigns", campaignID, "ab-test", "winner")

	return call[Campaign](ctx, s.client, http.MethodPost, path, params, opts)
}

func (s *CampaignService) SendTest(ctx context.Context, campaignID string, params SendTestCampaignParams, opts ...RequestOption) (*QueuedIDs, error) {
	return call[QueuedIDs](ctx, s.client, http.MethodPost, buildPath("campaigns", campaignID, "test"), params, opts)
}

func (s *CampaignService) ListVersions(ctx context.Context, campaignID string, params ListVersionsParams, opts ...RequestOption) (*DocumentVersionPage, error) {
	query := buildVersionsQuery(params)
	setVariant(query, opts)

	path := withQuery(buildPath("campaigns", campaignID, "versions"), query)

	return call[DocumentVersionPage](ctx, s.client, http.MethodGet, path, nil, opts)
}

func (s *CampaignService) CreateVersion(ctx context.Context, campaignID string, params CreateVersionParams, opts ...RequestOption) (*DocumentVersion, error) {
	path := buildVariantPath(opts, "campaigns", campaignID, "versions")

	return call[DocumentVersion](ctx, s.client, http.MethodPost, path, params, opts)
}

func (s *CampaignService) GetVersion(ctx context.Context, campaignID, versionID string, opts ...RequestOption) (*DocumentVersionDetail, error) {
	path := buildVariantPath(opts, "campaigns", campaignID, "versions", versionID)

	return call[DocumentVersionDetail](ctx, s.client, http.MethodGet, path, nil, opts)
}

func (s *CampaignService) UpdateVersion(ctx context.Context, campaignID, versionID string, params UpdateVersionParams, opts ...RequestOption) (*DocumentVersion, error) {
	path := buildVariantPath(opts, "campaigns", campaignID, "versions", versionID)

	return call[DocumentVersion](ctx, s.client, http.MethodPatch, path, params, opts)
}

func (s *CampaignService) RestoreVersion(ctx context.Context, campaignID, versionID string, opts ...RequestOption) (*Campaign, error) {
	path := buildVariantPath(opts, "campaigns", campaignID, "versions", versionID, "restore")

	return call[Campaign](ctx, s.client, http.MethodPost, path, nil, opts)
}

func setVariant(query url.Values, opts []RequestOption) {
	var config requestConfig
	for _, opt := range opts {
		opt(&config)
	}

	setQuery(query, "variant", string(config.variant))
}

func buildVariantPath(opts []RequestOption, segments ...string) string {
	query := url.Values{}
	setVariant(query, opts)

	return withQuery(buildPath(segments...), query)
}
