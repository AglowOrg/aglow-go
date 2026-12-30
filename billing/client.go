// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/agloworg/aglow-go/core"
)

const (
	defaultRequestTimeout = 30 * time.Second
	apiPrefix             = "/openapi/v1"
)

var billMonthRE = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// GatewayError is an error returned by the aglow gateway API.
type GatewayError struct {
	StatusCode int
	Code       int
	Message    string
}

func (e *GatewayError) Error() string {
	switch {
	case e.Code != 0 && e.StatusCode != 0:
		return fmt.Sprintf("aglow gateway error (HTTP %d, code %d): %s", e.StatusCode, e.Code, e.Message)
	case e.StatusCode != 0:
		return fmt.Sprintf("aglow gateway error (HTTP %d): %s", e.StatusCode, e.Message)
	default:
		return "aglow gateway error: " + e.Message
	}
}

// Client is a thin HTTP client for the aglow gateway billing/OpenAPI endpoints.
// The configured APIURL must point at the aglow API gateway (for example
// https://api.<domain>); the client appends /openapi/v1 paths and authenticates
// with the configured API key.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a billing client from an explicit Config.
func NewClient(cfg core.Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.APIURL), "/")
	if baseURL == "" {
		baseURL = core.DefaultAPIURL
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = defaultRequestTimeout
	}
	return &Client{
		baseURL:    baseURL,
		apiKey:     strings.TrimSpace(cfg.APIKey),
		httpClient: &http.Client{Timeout: timeout},
	}
}

// NewClientFromEnv creates a billing client using AGLOW_* / CUBE_* / E2B_*
// environment variables.
func NewClientFromEnv() *Client {
	return NewClient(core.NewConfigFromEnv())
}

func (c *Client) get(ctx context.Context, path string, query url.Values, accept string) ([]byte, http.Header, error) {
	target := c.baseURL + path
	if encoded := query.Encode(); encoded != "" {
		target += "?" + encoded
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, nil, &GatewayError{Message: fmt.Sprintf("invalid gateway request: %v", err)}
	}
	if accept == "" {
		accept = "application/json"
	}
	req.Header.Set("Accept", accept)
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, &GatewayError{Message: fmt.Sprintf("aglow gateway request failed: %v", err)}
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, nil, &GatewayError{StatusCode: resp.StatusCode, Message: fmt.Sprintf("read aglow gateway response: %v", readErr)}
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, nil, gatewayErrorFromBody(resp.StatusCode, body)
	}
	return body, resp.Header, nil
}

func gatewayErrorFromBody(status int, body []byte) *GatewayError {
	ge := &GatewayError{
		StatusCode: status,
		Message:    fmt.Sprintf("aglow gateway request failed with HTTP %d", status),
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return ge
	}
	var payload struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(trimmed, &payload); err == nil && (payload.Code != 0 || payload.Message != "") {
		ge.Code = payload.Code
		if payload.Message != "" {
			ge.Message = payload.Message
		}
		return ge
	}
	ge.Message = string(trimmed)
	return ge
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	body, _, err := c.get(ctx, path, query, "application/json")
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return &GatewayError{Message: "empty JSON response from aglow gateway"}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return &GatewayError{Message: fmt.Sprintf("invalid JSON response from aglow gateway: %v", err)}
	}
	return nil
}

func (c *Client) getList(ctx context.Context, path string, query url.Values) ([]byte, error) {
	body, _, err := c.get(ctx, path, query, "application/json")
	return body, err
}

func decodeList[T any](body []byte) ([]T, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []T{}, nil
	}
	if trimmed[0] == '[' {
		var items []T
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, &GatewayError{Message: fmt.Sprintf("invalid JSON list response from aglow gateway: %v", err)}
		}
		if items == nil {
			items = []T{}
		}
		return items, nil
	}
	var wrapper struct {
		Items []T `json:"items"`
	}
	if err := json.Unmarshal(trimmed, &wrapper); err != nil {
		return nil, &GatewayError{Message: fmt.Sprintf("invalid JSON list response from aglow gateway: %v", err)}
	}
	if wrapper.Items == nil {
		wrapper.Items = []T{}
	}
	return wrapper.Items, nil
}

func validateBillMonth(value string, required bool) error {
	if value == "" {
		if required {
			return errors.New("billMonth is required and must use YYYY-MM format")
		}
		return nil
	}
	if !billMonthRE.MatchString(value) {
		return fmt.Errorf("billMonth must use YYYY-MM format, got %q", value)
	}
	return nil
}

func setIf(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func meteringQuery(opts MeteringOptions, includeView, includeResource bool) (url.Values, error) {
	if err := validateBillMonth(opts.BillMonth, false); err != nil {
		return nil, err
	}
	q := url.Values{}
	setIf(q, "billMonth", opts.BillMonth)
	setIf(q, "mode", opts.Mode)
	if includeView {
		setIf(q, "view", opts.View)
	}
	setIf(q, "tagKey", opts.TagKey)
	if includeResource {
		setIf(q, "resourceId", opts.ResourceID)
	}
	setIf(q, "from", opts.From)
	setIf(q, "to", opts.To)
	return q, nil
}

// Overview returns the tenant billing overview for the requested bill month.
func (c *Client) Overview(ctx context.Context, opts OverviewOptions) (*Overview, error) {
	if err := validateBillMonth(opts.BillMonth, false); err != nil {
		return nil, err
	}
	q := url.Values{}
	setIf(q, "billMonth", opts.BillMonth)
	var out Overview
	if err := c.getJSON(ctx, apiPrefix+"/billing/overview", q, &out); err != nil {
		return nil, err
	}
	if out.Breakdown == nil {
		out.Breakdown = []BreakdownRow{}
	}
	return &out, nil
}

// Settlements returns the tenant's monthly bills and settlement records.
func (c *Client) Settlements(ctx context.Context) ([]Settlement, error) {
	body, err := c.getList(ctx, apiPrefix+"/billing/settlements", url.Values{})
	if err != nil {
		return nil, err
	}
	return decodeList[Settlement](body)
}

// Usage returns usage rows for the requested meter and bill month.
func (c *Client) Usage(ctx context.Context, opts UsageOptions) (*Usage, error) {
	if err := validateBillMonth(opts.BillMonth, false); err != nil {
		return nil, err
	}
	q := url.Values{}
	setIf(q, "billMonth", opts.BillMonth)
	setIf(q, "meterSlug", opts.MeterSlug)
	setIf(q, "windowSize", opts.WindowSize)
	var out Usage
	if err := c.getJSON(ctx, apiPrefix+"/billing/usage", q, &out); err != nil {
		return nil, err
	}
	if out.Rows == nil {
		out.Rows = []UsageWindow{}
	}
	return &out, nil
}

// Tags returns tag cost allocation rows for a required bill month and tag key.
func (c *Client) Tags(ctx context.Context, billMonth, tagKey string) ([]TagAllocation, error) {
	if err := validateBillMonth(billMonth, true); err != nil {
		return nil, err
	}
	if tagKey == "" {
		return nil, errors.New("tagKey is required")
	}
	q := url.Values{}
	q.Set("billMonth", billMonth)
	q.Set("tagKey", tagKey)
	body, err := c.getList(ctx, apiPrefix+"/billing/tags", q)
	if err != nil {
		return nil, err
	}
	return decodeList[TagAllocation](body)
}

// MeteringSummary returns a metering summary grouped by SKU/tag/time/resource.
func (c *Client) MeteringSummary(ctx context.Context, opts MeteringOptions) (*MeteringSummary, error) {
	q, err := meteringQuery(opts, true, true)
	if err != nil {
		return nil, err
	}
	var out MeteringSummary
	if err := c.getJSON(ctx, apiPrefix+"/metering/summary", q, &out); err != nil {
		return nil, err
	}
	if out.Rows == nil {
		out.Rows = []MeteringRow{}
	}
	if out.Tags == nil {
		out.Tags = []string{}
	}
	return &out, nil
}

// MeteringTrends returns metering trend buckets.
func (c *Client) MeteringTrends(ctx context.Context, opts TrendsOptions) ([]TrendBucket, error) {
	q := url.Values{}
	setIf(q, "siteCode", opts.SiteCode)
	setIf(q, "templateId", opts.TemplateID)
	if opts.Hours > 0 {
		q.Set("hours", strconv.Itoa(opts.Hours))
	}
	body, err := c.getList(ctx, apiPrefix+"/metering/trends", q)
	if err != nil {
		return nil, err
	}
	return decodeList[TrendBucket](body)
}

// MeteringExport downloads the metering summary CSV export.
func (c *Client) MeteringExport(ctx context.Context, opts MeteringOptions) (*ExportFile, error) {
	q, err := meteringQuery(opts, true, true)
	if err != nil {
		return nil, err
	}
	body, headers, err := c.get(ctx, apiPrefix+"/metering/export", q, "text/csv, application/octet-stream")
	if err != nil {
		return nil, err
	}
	return &ExportFile{
		Filename: filenameFromDisposition(headers.Get("Content-Disposition"), "metering-export.csv"),
		Content:  body,
	}, nil
}

// ResourceSlices returns metering time slices for one resource.
func (c *Client) ResourceSlices(ctx context.Context, resourceID string, opts MeteringOptions) (*MeteringSummary, error) {
	if resourceID == "" {
		return nil, errors.New("resourceID is required")
	}
	q, err := meteringQuery(opts, false, false)
	if err != nil {
		return nil, err
	}
	path := apiPrefix + "/metering/resources/" + url.PathEscape(resourceID) + "/slices"
	var out MeteringSummary
	if err := c.getJSON(ctx, path, q, &out); err != nil {
		return nil, err
	}
	if out.Rows == nil {
		out.Rows = []MeteringRow{}
	}
	if out.Tags == nil {
		out.Tags = []string{}
	}
	return &out, nil
}

// Quotas returns tenant quota limits and realtime usage.
func (c *Client) Quotas(ctx context.Context) (*QuotaSnapshot, error) {
	var out QuotaSnapshot
	if err := c.getJSON(ctx, apiPrefix+"/quotas", url.Values{}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Events returns a page of tenant lifecycle/audit events.
func (c *Client) Events(ctx context.Context, opts EventsOptions) (*EventPage, error) {
	q := url.Values{}
	setIf(q, "level", opts.Level)
	setIf(q, "range", opts.Range)
	setIf(q, "search", opts.Search)
	setIf(q, "siteCode", opts.SiteCode)
	if opts.Page > 0 {
		q.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PageSize > 0 {
		q.Set("pageSize", strconv.Itoa(opts.PageSize))
	}
	var out EventPage
	if err := c.getJSON(ctx, apiPrefix+"/events", q, &out); err != nil {
		return nil, err
	}
	if out.Items == nil {
		out.Items = []TenantEvent{}
	}
	return &out, nil
}

// EventsExport downloads the tenant events CSV export.
func (c *Client) EventsExport(ctx context.Context, opts EventsOptions) (*ExportFile, error) {
	q := url.Values{}
	setIf(q, "level", opts.Level)
	setIf(q, "range", opts.Range)
	setIf(q, "search", opts.Search)
	setIf(q, "siteCode", opts.SiteCode)
	body, headers, err := c.get(ctx, apiPrefix+"/events/export", q, "text/csv, application/octet-stream")
	if err != nil {
		return nil, err
	}
	return &ExportFile{
		Filename: filenameFromDisposition(headers.Get("Content-Disposition"), "events-export.csv"),
		Content:  body,
	}, nil
}

func filenameFromDisposition(disposition, fallback string) string {
	if strings.TrimSpace(disposition) == "" {
		return fallback
	}
	_, params, err := mime.ParseMediaType(disposition)
	if err != nil {
		return fallback
	}
	name := strings.TrimSpace(params["filename"])
	if name == "" {
		return fallback
	}
	name = strings.ReplaceAll(name, "\\", "/")
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}
	if name == "" {
		return fallback
	}
	return name
}
