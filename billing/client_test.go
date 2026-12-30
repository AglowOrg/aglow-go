// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package billing

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

type recordedRequest struct {
	path   string
	query  url.Values
	apiKey string
}

type fakeGateway struct {
	mu       sync.Mutex
	requests []recordedRequest
	failCode int
	failBody string
	nullData bool
}

func (g *fakeGateway) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		g.requests = append(g.requests, recordedRequest{
			path:   r.URL.Path,
			query:  r.URL.Query(),
			apiKey: r.Header.Get("X-API-Key"),
		})
		failCode := g.failCode
		failBody := g.failBody
		nullData := g.nullData
		g.mu.Unlock()

		if failCode != 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(failCode)
			_, _ = w.Write([]byte(failBody))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/openapi/v1/billing/overview":
			_, _ = w.Write([]byte(`{
				"billMonth":"2026-12","creditLimit":"1000.50","mtd":"12.34","unpaid":"1.00",
				"occupied":"13.34","remaining":"987.16","usagePct":1.3,"alertThreshold":80,
				"breakdown":[{"skuCode":"cpu","label":"CPU","usage":"4.5","amount":"12.34"}]
			}`))
		case r.URL.Path == "/openapi/v1/billing/settlements":
			if nullData {
				_, _ = w.Write([]byte(`{"items":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{
				"id":"accruing-2026-12","billMonth":"2026-12","tenantId":"t-1","invoiceId":"",
				"invoiceAmount":"12.34","status":"accruing","createdAt":"2026-12-25T00:00:00Z",
				"period":"2026-12","accruingAmount":"12.34"
			}]}`))
		case r.URL.Path == "/openapi/v1/billing/usage":
			_, _ = w.Write([]byte(`{
				"meterSlug":"platform_credit_spend","windowSize":"HOUR","total":"12.34",
				"rows":[{"windowStart":"2026-12-01T00:00:00Z","windowEnd":"2026-12-02T00:00:00Z","subject":"t-1","value":"1.25"}]
			}`))
		case r.URL.Path == "/openapi/v1/billing/tags":
			if nullData {
				_, _ = w.Write([]byte(`null`))
				return
			}
			_, _ = w.Write([]byte(`[{"tagValue":"proj-a","amount":"3.21"}]`))
		case r.URL.Path == "/openapi/v1/metering/summary", strings.HasPrefix(r.URL.Path, "/openapi/v1/metering/resources/"):
			_, _ = w.Write([]byte(`{
				"billMonth":"2026-12","mode":"range","range":"","view":"tag",
				"from":"2026-12-01T00:00:00Z","to":"2026-12-15T23:59:59Z",
				"rows":[{"key":"cpu","label":"CPU","tags":{"project":"proj-a"},"compute":"10.00",
					"storageNet":"1.00","token":"0","usage":"11.00","amount":"12.34","resources":1}],
				"total":"12.34","tags":["project"]
			}`))
		case r.URL.Path == "/openapi/v1/metering/trends":
			_, _ = w.Write([]byte(`{"items":[{"bucket":"2026-12-25T00:00:00Z","label":"00:00","running":2,"hibernated":1,"cpu":4,"memGib":8}]}`))
		case r.URL.Path == "/openapi/v1/metering/export":
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="metering-2026-12.csv"`)
			_, _ = w.Write([]byte("\xef\xbb\xbfkey,amount\ncpu,12.34\n"))
		case r.URL.Path == "/openapi/v1/quotas":
			_, _ = w.Write([]byte(`{
				"maxConcurrency":10,"maxTotalCpu":40,"maxTotalMemGib":80,"maxTotalStorageGb":500,
				"maxSingleCpu":8,"maxSingleMemGib":16,"maxSingleDiskGb":100,"maxSingleVolGb":200,
				"maxRuntimeHours":24,"usedConcurrency":2,"usedCpu":4,"usedMemGib":8,"usedStorageGb":20
			}`))
		case r.URL.Path == "/openapi/v1/events":
			_, _ = w.Write([]byte(`{
				"items":[{"eventId":"evt-1","sandboxId":"sb-1","eventType":"sandbox.created",
					"source":"gateway","level":"normal","payload":{"templateId":"tpl-x"},
					"occurredAt":"2026-12-25T00:00:00Z"}],
				"total":1,"page":2,"pageSize":10
			}`))
		case r.URL.Path == "/openapi/v1/events/export":
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", "attachment; filename=events.csv")
			_, _ = w.Write([]byte("eventId,eventType\nevt-1,sandbox.created\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":40401,"message":"not found"}`))
		}
	})
}

func (g *fakeGateway) snapshotRequests() []recordedRequest {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]recordedRequest, len(g.requests))
	copy(out, g.requests)
	return out
}

func newTestClient(t *testing.T) (*Client, *fakeGateway) {
	t.Helper()
	gw := &fakeGateway{}
	srv := httptest.NewServer(gw.handler())
	t.Cleanup(srv.Close)
	return newClientFromEnvAt(t, srv.URL, "full-key"), gw
}

func newClientFromEnvAt(t *testing.T, apiURL, apiKey string) *Client {
	t.Helper()
	t.Setenv("AGLOW_API_URL", apiURL)
	t.Setenv("AGLOW_API_KEY", apiKey)
	return NewClientFromEnv()
}

func TestBillingAndMeteringQueries(t *testing.T) {
	client, gw := newTestClient(t)
	ctx := context.Background()

	overview, err := client.Overview(ctx, OverviewOptions{BillMonth: "2026-12"})
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if overview.BillMonth != "2026-12" || overview.CreditLimit != "1000.50" || overview.MTD != "12.34" {
		t.Fatalf("unexpected overview: %+v", overview)
	}
	if overview.UsagePct != 1.3 || overview.AlertThreshold != 80 || len(overview.Breakdown) != 1 {
		t.Fatalf("unexpected overview fields: %+v", overview)
	}
	if overview.Breakdown[0].SkuCode != "cpu" || overview.Breakdown[0].Amount != "12.34" {
		t.Fatalf("unexpected breakdown: %+v", overview.Breakdown[0])
	}

	settlements, err := client.Settlements(ctx)
	if err != nil {
		t.Fatalf("Settlements: %v", err)
	}
	if len(settlements) != 1 || settlements[0].InvoiceAmount != "12.34" {
		t.Fatalf("unexpected settlements: %+v", settlements)
	}
	if settlements[0].AccruingAmount == nil || *settlements[0].AccruingAmount != "12.34" {
		t.Fatalf("unexpected accruing amount: %+v", settlements[0])
	}

	usage, err := client.Usage(ctx, UsageOptions{BillMonth: "2026-12", WindowSize: "HOUR"})
	if err != nil {
		t.Fatalf("Usage: %v", err)
	}
	if usage.Total != "12.34" || len(usage.Rows) != 1 || usage.Rows[0].Value != "1.25" {
		t.Fatalf("unexpected usage: %+v", usage)
	}

	tags, err := client.Tags(ctx, "2026-12", "project")
	if err != nil {
		t.Fatalf("Tags: %v", err)
	}
	if len(tags) != 1 || tags[0].TagValue != "proj-a" || tags[0].Amount != "3.21" {
		t.Fatalf("unexpected tags: %+v", tags)
	}

	summary, err := client.MeteringSummary(ctx, MeteringOptions{
		BillMonth: "2026-12",
		Mode:      "range",
		View:      "tag",
		TagKey:    "project",
		From:      "2026-12-01",
		To:        "2026-12-15",
	})
	if err != nil {
		t.Fatalf("MeteringSummary: %v", err)
	}
	if summary.View != "tag" || summary.Total != "12.34" || len(summary.Rows) != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.Rows[0].Compute != "10.00" || summary.Rows[0].Tags["project"] != "proj-a" {
		t.Fatalf("unexpected summary row: %+v", summary.Rows[0])
	}
	if len(summary.Tags) != 1 || summary.Tags[0] != "project" {
		t.Fatalf("unexpected summary tags: %+v", summary.Tags)
	}

	trends, err := client.MeteringTrends(ctx, TrendsOptions{Hours: 12})
	if err != nil {
		t.Fatalf("MeteringTrends: %v", err)
	}
	if len(trends) != 1 || trends[0].Running != 2 || trends[0].MemGiB != 8 {
		t.Fatalf("unexpected trends: %+v", trends)
	}

	slices, err := client.ResourceSlices(ctx, "sbx-1", MeteringOptions{BillMonth: "2026-12"})
	if err != nil {
		t.Fatalf("ResourceSlices: %v", err)
	}
	if len(slices.Rows) != 1 || slices.Rows[0].Key != "cpu" {
		t.Fatalf("unexpected slices: %+v", slices)
	}

	quotas, err := client.Quotas(ctx)
	if err != nil {
		t.Fatalf("Quotas: %v", err)
	}
	if quotas.MaxConcurrency != 10 || quotas.UsedCPU != 4 {
		t.Fatalf("unexpected quotas: %+v", quotas)
	}

	requests := gw.snapshotRequests()
	for _, req := range requests {
		if req.apiKey != "full-key" {
			t.Fatalf("request %s missing API key: %+v", req.path, req)
		}
	}
	overviewReq := findRequest(t, requests, "/openapi/v1/billing/overview")
	if overviewReq.query.Get("billMonth") != "2026-12" {
		t.Fatalf("unexpected overview query: %v", overviewReq.query)
	}
	usageReq := findRequest(t, requests, "/openapi/v1/billing/usage")
	if usageReq.query.Get("billMonth") != "2026-12" || usageReq.query.Get("windowSize") != "HOUR" {
		t.Fatalf("unexpected usage query: %v", usageReq.query)
	}
	summaryReq := findRequest(t, requests, "/openapi/v1/metering/summary")
	if summaryReq.query.Get("mode") != "range" || summaryReq.query.Get("view") != "tag" ||
		summaryReq.query.Get("tagKey") != "project" || summaryReq.query.Get("from") != "2026-12-01" ||
		summaryReq.query.Get("to") != "2026-12-15" {
		t.Fatalf("unexpected summary query: %v", summaryReq.query)
	}
	sliceReq := findRequest(t, requests, "/openapi/v1/metering/resources/sbx-1/slices")
	if sliceReq.query.Get("billMonth") != "2026-12" || sliceReq.query.Get("view") != "" {
		t.Fatalf("unexpected slices query: %v", sliceReq.query)
	}
}

func TestEventsAndExports(t *testing.T) {
	client, gw := newTestClient(t)
	ctx := context.Background()

	events, err := client.Events(ctx, EventsOptions{
		Level:    "warning",
		Range:    "24h",
		Search:   "sb-1",
		SiteCode: "cn",
		Page:     2,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("Events: %v", err)
	}
	if events.Total != 1 || events.Page != 2 || len(events.Items) != 1 {
		t.Fatalf("unexpected events: %+v", events)
	}
	if events.Items[0].Payload["templateId"] != "tpl-x" || events.Items[0].EventID != "evt-1" {
		t.Fatalf("unexpected event item: %+v", events.Items[0])
	}

	meteringCSV, err := client.MeteringExport(ctx, MeteringOptions{BillMonth: "2026-12"})
	if err != nil {
		t.Fatalf("MeteringExport: %v", err)
	}
	if meteringCSV.Filename != "metering-2026-12.csv" || !strings.Contains(string(meteringCSV.Content), "cpu,12.34") {
		t.Fatalf("unexpected metering export: %+v", meteringCSV)
	}

	eventsCSV, err := client.EventsExport(ctx, EventsOptions{Level: "warning"})
	if err != nil {
		t.Fatalf("EventsExport: %v", err)
	}
	if eventsCSV.Filename != "events.csv" || !strings.Contains(string(eventsCSV.Content), "evt-1") {
		t.Fatalf("unexpected events export: %+v", eventsCSV)
	}

	eventsReq := findRequest(t, gw.snapshotRequests(), "/openapi/v1/events")
	if eventsReq.query.Get("level") != "warning" || eventsReq.query.Get("page") != "2" ||
		eventsReq.query.Get("pageSize") != "10" {
		t.Fatalf("unexpected events query: %v", eventsReq.query)
	}
}

func TestNullListsAndErrors(t *testing.T) {
	client, gw := newTestClient(t)
	ctx := context.Background()

	gw.mu.Lock()
	gw.nullData = true
	gw.mu.Unlock()
	settlements, err := client.Settlements(ctx)
	if err != nil || len(settlements) != 0 {
		t.Fatalf("null settlements: %+v %v", settlements, err)
	}
	tags, err := client.Tags(ctx, "2026-12", "project")
	if err != nil || len(tags) != 0 {
		t.Fatalf("null tags: %+v %v", tags, err)
	}

	gw.mu.Lock()
	gw.nullData = false
	gw.failCode = http.StatusForbidden
	gw.failBody = `{"code":40302,"message":"api key scope does not permit gateway operations"}`
	gw.mu.Unlock()
	_, err = client.Overview(ctx, OverviewOptions{})
	var gwErr *GatewayError
	if !errors.As(err, &gwErr) {
		t.Fatalf("expected GatewayError, got %v", err)
	}
	if gwErr.StatusCode != 403 || gwErr.Code != 40302 || !strings.Contains(gwErr.Message, "scope") {
		t.Fatalf("unexpected gateway error: %+v", gwErr)
	}

	gw.mu.Lock()
	gw.failCode = http.StatusBadRequest
	gw.failBody = `{"code":40001,"message":"invalid time format"}`
	gw.mu.Unlock()
	_, err = client.MeteringSummary(ctx, MeteringOptions{From: "bad-time"})
	if !errors.As(err, &gwErr) || gwErr.StatusCode != 400 || gwErr.Code != 40001 {
		t.Fatalf("unexpected bad request error: %v", err)
	}

	before := len(gw.snapshotRequests())
	if _, err := client.Overview(ctx, OverviewOptions{BillMonth: "2026/12"}); err == nil || !strings.Contains(err.Error(), "YYYY-MM") {
		t.Fatalf("expected billMonth validation error, got %v", err)
	}
	if _, err := client.Tags(ctx, "2026-12", ""); err == nil || !strings.Contains(err.Error(), "tagKey") {
		t.Fatalf("expected tagKey validation error, got %v", err)
	}
	if _, err := client.ResourceSlices(ctx, "", MeteringOptions{}); err == nil || !strings.Contains(err.Error(), "resourceID") {
		t.Fatalf("expected resourceID validation error, got %v", err)
	}
	if len(gw.snapshotRequests()) != before {
		t.Fatal("validation errors must not issue HTTP requests")
	}
}

func TestDefaultGatewayURL(t *testing.T) {
	t.Setenv("AGLOW_API_URL", "")
	t.Setenv("CUBE_API_URL", "")
	t.Setenv("E2B_API_URL", "")
	client := NewClientFromEnv()
	if client.baseURL != "http://127.0.0.1:8080" {
		t.Fatalf("baseURL = %q", client.baseURL)
	}
}

func TestDecodeListFormats(t *testing.T) {
	for _, raw := range []string{`null`, `{"items":null}`, `[]`, `{"items":[]}`} {
		items, err := decodeList[TagAllocation]([]byte(raw))
		if err != nil || len(items) != 0 {
			t.Fatalf("decodeList(%s) = %+v, %v", raw, items, err)
		}
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(`{"ok":true}`), &payload); err != nil || payload["ok"] != true {
		t.Fatalf("sanity json check failed: %v", err)
	}
}

func findRequest(t *testing.T, requests []recordedRequest, path string) recordedRequest {
	t.Helper()
	for _, req := range requests {
		if req.path == path {
			return req
		}
	}
	t.Fatalf("request %s not recorded", path)
	return recordedRequest{}
}
