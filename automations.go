package inboxjot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

type AutomationStatus string

const (
	AutomationDraft AutomationStatus = "draft"
	AutomationOn    AutomationStatus = "on"
	AutomationOff   AutomationStatus = "off"
)

type AutomationTriggerType string

const (
	TriggerEvent           AutomationTriggerType = "event"
	TriggerTopicSubscribed AutomationTriggerType = "topic_subscribed"
	TriggerSegmentAdded    AutomationTriggerType = "segment_added"
	TriggerSegmentMatched  AutomationTriggerType = "segment_matched"
	TriggerDateProperty    AutomationTriggerType = "date_property"
)

type AutomationStepType string

const (
	StepSendEmail     AutomationStepType = "send_email"
	StepWait          AutomationStepType = "wait"
	StepWaitForEvent  AutomationStepType = "wait_for_event"
	StepCheckIf       AutomationStepType = "check_if"
	StepRandomSplit   AutomationStepType = "random_split"
	StepUpdateContact AutomationStepType = "update_contact"
	StepUpdateTopic   AutomationStepType = "update_topic"
	StepUpdateSegment AutomationStepType = "update_segment"
	StepTrackEvent    AutomationStepType = "track_event"
)

type WaitUnit string

const (
	WaitMinutes WaitUnit = "minutes"
	WaitHours   WaitUnit = "hours"
	WaitDays    WaitUnit = "days"
)

type TimeoutAction string

const (
	TimeoutContinue TimeoutAction = "continue"
	TimeoutBranch   TimeoutAction = "branch"
)

type ListAutomationsParams struct {
	Query     string
	Status    []AutomationStatus
	Sort      string // "updated", "name" or "entered"
	Direction string // "asc" or "desc"
	After     string
	Before    string
	PerPage   int
}

type CreateAutomationParams struct {
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Trigger     *AutomationTrigger `json:"trigger,omitempty"`
	// Steps holds each step by its id. The ID of a step is the same as its key.
	Steps map[string]AutomationStep `json:"steps,omitempty"`
	// FirstStepID is required when there are steps.
	FirstStepID  string          `json:"first_step_id,omitempty"`
	Exit         *AutomationExit `json:"exit,omitempty"`
	AllowReentry bool            `json:"allow_reentry,omitempty"`
}

// UpdateAutomationParams changes the fields that are set.
type UpdateAutomationParams struct {
	Name        Nullable[string]            `json:"name,omitzero"`
	Description Nullable[string]            `json:"description,omitzero"`
	Trigger     Nullable[AutomationTrigger] `json:"trigger,omitzero"`
	// Steps replaces every step. Keep the ids of the steps that stay.
	Steps       map[string]AutomationStep `json:"steps,omitzero"`
	FirstStepID Nullable[string]          `json:"first_step_id,omitzero"`
	// Exit is what ends a run early. Null[AutomationExit]() removes it.
	Exit         Nullable[AutomationExit] `json:"exit,omitzero"`
	AllowReentry *bool                    `json:"allow_reentry,omitempty"`
	// ExitWaitingContacts removes a step where contacts wait. They leave when the
	// automation turns on again. Without it, the update fails with ErrContactsWaiting.
	ExitWaitingContacts bool `json:"exit_waiting_contacts,omitempty"`
}

type UpdateAutomationStatusParams struct {
	Status AutomationStatus `json:"status"`
}

type AutomationOperator string

const (
	AutomationOperatorIs                 AutomationOperator = "is"
	AutomationOperatorIsNot              AutomationOperator = "is_not"
	AutomationOperatorContains           AutomationOperator = "contains"
	AutomationOperatorNotContains        AutomationOperator = "not_contains"
	AutomationOperatorStartsWith         AutomationOperator = "starts_with"
	AutomationOperatorEndsWith           AutomationOperator = "ends_with"
	AutomationOperatorIsSet              AutomationOperator = "is_set"
	AutomationOperatorIsNotSet           AutomationOperator = "is_not_set"
	AutomationOperatorEquals             AutomationOperator = "equals"
	AutomationOperatorNotEquals          AutomationOperator = "not_equals"
	AutomationOperatorGreaterThan        AutomationOperator = "greater_than"
	AutomationOperatorLessThan           AutomationOperator = "less_than"
	AutomationOperatorWithin             AutomationOperator = "within"
	AutomationOperatorNotWithin          AutomationOperator = "not_within"
	AutomationOperatorBefore             AutomationOperator = "before"
	AutomationOperatorAfter              AutomationOperator = "after"
	AutomationOperatorIn                 AutomationOperator = "in"
	AutomationOperatorNotIn              AutomationOperator = "not_in"
	AutomationOperatorAtLeast            AutomationOperator = "at_least"
	AutomationOperatorNever              AutomationOperator = "never"
	AutomationOperatorGreaterThanOrEqual AutomationOperator = "greater_than_or_equal"
	AutomationOperatorLessThanOrEqual    AutomationOperator = "less_than_or_equal"
	AutomationOperatorBetween            AutomationOperator = "between"
	AutomationOperatorInNext             AutomationOperator = "in_next"
	AutomationOperatorMoreThanAgo        AutomationOperator = "more_than_ago"
	AutomationOperatorAnniversary        AutomationOperator = "anniversary"
	AutomationOperatorHappened           AutomationOperator = "happened"
	AutomationOperatorNotHappened        AutomationOperator = "not_happened"
	AutomationOperatorOpened             AutomationOperator = "opened"
	AutomationOperatorNotOpened          AutomationOperator = "not_opened"
	AutomationOperatorClicked            AutomationOperator = "clicked"
	AutomationOperatorNotClicked         AutomationOperator = "not_clicked"
)

// AutomationCondition is one rule, or a group of rules when Rules is set.
type AutomationCondition struct {
	Field    string                `json:"field,omitempty"`
	Operator AutomationOperator    `json:"operator,omitempty"`
	Value    any                   `json:"value,omitempty"`
	Filter   *AutomationConditions `json:"filter,omitempty"`
	Match    SegmentMatch          `json:"match,omitempty"`
	Rules    []AutomationCondition `json:"rules,omitempty"`
}

type AutomationConditions struct {
	Match SegmentMatch          `json:"match"`
	Rules []AutomationCondition `json:"rules"`
}

// AutomationTrigger holds the fields of every trigger type. Type says which ones are set.
type AutomationTrigger struct {
	Type       AutomationTriggerType `json:"type"`
	Event      string                `json:"event"`
	Conditions *AutomationConditions `json:"conditions,omitempty"`
	TopicID    string                `json:"topic_id,omitempty"`
	SegmentID  string                `json:"segment_id,omitempty"`
	Property   string                `json:"property,omitempty"`
	OffsetDays int                   `json:"offset_days,omitempty"`
	Time       string                `json:"time,omitempty"`
	TimeZone   string                `json:"time_zone,omitempty"`
	Yearly     bool                  `json:"yearly,omitempty"`
}

type WaitWindow struct {
	Days     []string `json:"days"`
	Start    string   `json:"start"`
	End      string   `json:"end"`
	TimeZone string   `json:"time_zone"`
}

// AutomationPath is a path of a wait_for_event, check_if or random_split step.
type AutomationPath struct {
	Name       *string               `json:"name"`
	Event      string                `json:"event"`
	Conditions *AutomationConditions `json:"conditions"`
	Percent    int                   `json:"percent"`
	Next       *string               `json:"next"`
}

// AutomationStep holds the fields of every step type. Type says which ones are set.
type AutomationStep struct {
	ID            string             `json:"id"`
	Type          AutomationStepType `json:"type"`
	Next          *string            `json:"next"`
	TemplateID    *string            `json:"template_id"`
	From          string             `json:"from"`
	Subject       string             `json:"subject"`
	Amount        int                `json:"amount"`
	Unit          WaitUnit           `json:"unit"`
	Window        *WaitWindow        `json:"window"`
	Paths         []AutomationPath   `json:"paths"`
	TimeoutAmount int                `json:"timeout_amount"`
	TimeoutUnit   WaitUnit           `json:"timeout_unit"`
	OnTimeout     TimeoutAction      `json:"on_timeout"`
	TimeoutNext   *string            `json:"timeout_next"`
	No            *string            `json:"no"`
	Field         string             `json:"field"`
	Value         string             `json:"value"`
	Action        string             `json:"action"` // "subscribe", "unsubscribe", "add" or "remove"
	TopicID       *string            `json:"topic_id"`
	SegmentID     *string            `json:"segment_id"`
	Event         string             `json:"event"`
	Data          map[string]string  `json:"data"`
}

// MarshalJSON writes only the fields that belong to the type of the step.
func (s AutomationStep) MarshalJSON() ([]byte, error) {
	body := map[string]any{"id": s.ID, "type": s.Type}
	if s.Type != StepCheckIf && s.Type != StepRandomSplit && s.Type != StepWaitForEvent {
		body["next"] = s.Next
	}

	switch s.Type {
	case StepSendEmail:
		body["template_id"], body["from"], body["subject"] = s.TemplateID, s.From, s.Subject
	case StepWait:
		body["amount"], body["unit"] = s.Amount, s.Unit
		if s.Window != nil {
			body["window"] = s.Window
		}
	case StepWaitForEvent:
		body["paths"] = s.encodePaths()
		body["timeout_amount"], body["timeout_unit"] = s.TimeoutAmount, s.TimeoutUnit
		if s.OnTimeout != "" {
			body["on_timeout"] = s.OnTimeout
		}
		if s.TimeoutNext != nil {
			body["timeout_next"] = s.TimeoutNext
		}
	case StepCheckIf:
		body["paths"], body["no"] = s.encodePaths(), s.No
	case StepRandomSplit:
		body["paths"] = s.encodePaths()
	case StepUpdateContact:
		body["field"], body["value"] = s.Field, s.Value
	case StepUpdateTopic:
		body["action"], body["topic_id"] = s.Action, s.TopicID
	case StepUpdateSegment:
		body["action"], body["segment_id"] = s.Action, s.SegmentID
	case StepTrackEvent:
		body["event"] = s.Event
		if s.Data != nil {
			body["data"] = s.Data
		}
	}

	return json.Marshal(body)
}

func (s AutomationStep) encodePaths() []map[string]any {
	paths := make([]map[string]any, 0, len(s.Paths))
	for _, path := range s.Paths {
		body := map[string]any{"next": path.Next}
		if path.Name != nil {
			body["name"] = path.Name
		}
		if s.Type == StepWaitForEvent {
			body["event"] = path.Event
		}
		if s.Type == StepRandomSplit {
			body["percent"] = path.Percent
		}
		if path.Conditions != nil {
			body["conditions"] = path.Conditions
		}
		paths = append(paths, body)
	}

	return paths
}

type AutomationExitEvent struct {
	Event      string                `json:"event"`
	Conditions *AutomationConditions `json:"conditions,omitempty"`
}

type AutomationExit struct {
	Events     []AutomationExitEvent `json:"events,omitempty"`
	Conditions *AutomationConditions `json:"conditions,omitempty"`
}

type Automation struct {
	ID             string                    `json:"id"`
	WorkspaceID    string                    `json:"workspace_id"`
	Name           string                    `json:"name"`
	Description    *string                   `json:"description"`
	Status         AutomationStatus          `json:"status"`
	Trigger        *AutomationTrigger        `json:"trigger"`
	Steps          map[string]AutomationStep `json:"steps"`
	FirstStepID    *string                   `json:"first_step_id"`
	Exit           *AutomationExit           `json:"exit"`
	AllowReentry   bool                      `json:"allow_reentry"`
	EnteredCount   int                       `json:"entered_count"`
	ActiveCount    int                       `json:"active_count"`
	CompletedCount int                       `json:"completed_count"`
	ExitedCount    int                       `json:"exited_count"`
	SentCount      int                       `json:"sent_count"`
	CreatorID      string                    `json:"creator_id"`
	TurnedOnAt     *time.Time                `json:"turned_on_at"`
	CreatedAt      time.Time                 `json:"created_at"`
	UpdatedAt      time.Time                 `json:"updated_at"`
}

type AutomationTemplate struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Subject   string `json:"subject"`
	From      string `json:"from"`
	Preheader string `json:"preheader"`
}

type AutomationSegment struct {
	ID   string      `json:"id"`
	Name string      `json:"name"`
	Type SegmentType `json:"type"`
}

type AutomationStepStats struct {
	Waiting      int64   `json:"waiting"`
	Sent         int64   `json:"sent"`
	Opened       int64   `json:"opened"`
	Clicked      int64   `json:"clicked"`
	Unsubscribed int64   `json:"unsubscribed"`
	Yes          int64   `json:"yes"`
	No           int64   `json:"no"`
	Paths        []int64 `json:"paths"`
}

type AutomationProblem struct {
	StepID  *string `json:"step_id"`
	Message string  `json:"message"`
}

type AutomationDetail struct {
	Automation
	TriggerLabel *string                        `json:"trigger_label"`
	Templates    []AutomationTemplate           `json:"templates"`
	Segments     []AutomationSegment            `json:"segments"`
	StepStats    map[string]AutomationStepStats `json:"step_stats"`
	Problems     []AutomationProblem            `json:"problems"`
	// ETag is the version of the automation. Pass it to WithIfMatch.
	ETag string `json:"etag"`
}

type AutomationListItem struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Description  *string            `json:"description"`
	Status       AutomationStatus   `json:"status"`
	Trigger      *AutomationTrigger `json:"trigger"`
	EnteredCount int                `json:"entered_count"`
	ActiveCount  int                `json:"active_count"`
	SentCount    int                `json:"sent_count"`
	TurnedOnAt   *time.Time         `json:"turned_on_at"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
	TriggerLabel *string            `json:"trigger_label"`
}

type AutomationPage struct {
	Data       []AutomationListItem `json:"data"`
	NextCursor *string              `json:"next_cursor"`
	PrevCursor *string              `json:"prev_cursor"`
}

type AutomationService struct {
	client *Client
}

func (s *AutomationService) List(ctx context.Context, params ListAutomationsParams, opts ...RequestOption) (*AutomationPage, error) {
	query := url.Values{}
	setQuery(query, "query", params.Query)
	setStatuses(query, params.Status)
	setQuery(query, "sort", params.Sort)
	setQuery(query, "direction", params.Direction)
	setPage(query, params.After, params.Before, params.PerPage)

	return call[AutomationPage](ctx, s.client, http.MethodGet, withQuery("/v1/automations", query), nil, opts)
}

func (s *AutomationService) Get(ctx context.Context, automationID string, opts ...RequestOption) (*AutomationDetail, error) {
	return call[AutomationDetail](ctx, s.client, http.MethodGet, buildPath("automations", automationID), nil, opts)
}

// Create makes an automation as a draft, with its trigger, steps and exit rules. When the
// steps do not connect, the error lists every problem.
func (s *AutomationService) Create(ctx context.Context, params CreateAutomationParams, opts ...RequestOption) (*AutomationDetail, error) {
	return call[AutomationDetail](ctx, s.client, http.MethodPost, "/v1/automations", params, opts)
}

// Update changes the fields that are set. Turn the automation off before you change its
// trigger, steps or exit rules.
func (s *AutomationService) Update(ctx context.Context, automationID string, params UpdateAutomationParams, opts ...RequestOption) (*AutomationDetail, error) {
	return call[AutomationDetail](ctx, s.client, http.MethodPatch, buildPath("automations", automationID), params, opts)
}

// Delete removes an automation and its runs. Turn it off first.
func (s *AutomationService) Delete(ctx context.Context, automationID string, opts ...RequestOption) (*StatusOK, error) {
	return call[StatusOK](ctx, s.client, http.MethodDelete, buildPath("automations", automationID), nil, opts)
}

func (s *AutomationService) UpdateStatus(ctx context.Context, automationID string, params UpdateAutomationStatusParams, opts ...RequestOption) (*AutomationDetail, error) {
	return call[AutomationDetail](ctx, s.client, http.MethodPost, buildPath("automations", automationID, "status"), params, opts)
}
