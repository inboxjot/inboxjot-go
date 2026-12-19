package inboxjot

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

type GetStatsParams struct {
	From      string // YYYY-MM-DD
	To        string // YYYY-MM-DD
	TimeZone  string
	DomainIDs []string
	Kind      string // "transactional" or "campaign"
	Source    string // "api", "smtp", "dashboard", "mcp", "campaign" or "automation"
	Compare   bool
}

type StatTotals struct {
	Sent         int64 `json:"sent"`
	Delivered    int64 `json:"delivered"`
	Opened       int64 `json:"opened"`
	Clicked      int64 `json:"clicked"`
	Bounced      int64 `json:"bounced"`
	SoftBounced  int64 `json:"soft_bounced"`
	Complained   int64 `json:"complained"`
	Unsubscribed int64 `json:"unsubscribed"`
}

type DailyStat struct {
	StatTotals
	Day string `json:"day"`
}

type PreviousStats struct {
	From  string      `json:"from"`
	To    string      `json:"to"`
	Stats []DailyStat `json:"stats"`
	Total StatTotals  `json:"total"`
}

type DomainSent struct {
	DomainID string `json:"domain_id"`
	Sent     int    `json:"sent"`
}

type LinkClicks struct {
	URL    string `json:"url"`
	Clicks int    `json:"clicks"`
}

type Stats struct {
	From        string         `json:"from"`
	To          string         `json:"to"`
	TimeZone    string         `json:"tz"`
	Stats       []DailyStat    `json:"stats"`
	Total       StatTotals     `json:"total"`
	Previous    *PreviousStats `json:"previous"`
	Domains     []DomainSent   `json:"domains"`
	Links       []LinkClicks   `json:"links"`
	Sources     map[string]int `json:"sources"`
	RefreshedAt string         `json:"refreshed_at"`
}

type StatsService struct {
	client *Client
}

func (s *StatsService) Get(ctx context.Context, params GetStatsParams, opts ...RequestOption) (*Stats, error) {
	query := url.Values{}
	setQuery(query, "from", params.From)
	setQuery(query, "to", params.To)
	setQuery(query, "tz", params.TimeZone)
	setQuery(query, "domain_ids", strings.Join(params.DomainIDs, ","))
	setQuery(query, "kind", params.Kind)
	setQuery(query, "source", params.Source)
	if params.Compare {
		query.Set("compare", "true")
	}

	return call[Stats](ctx, s.client, http.MethodGet, withQuery("/v1/stats", query), nil, opts)
}
