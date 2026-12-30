// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/agloworg/aglow-go/core"
	cubesandbox "github.com/tencentcloud/CubeSandbox/sdk/go"
)

func TestResizeSandboxContractAndResponse(t *testing.T) {
	var mu sync.Mutex
	var requests []struct {
		method string
		path   string
		auth   string
		body   map[string]any
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		mu.Lock()
		requests = append(requests, struct {
			method string
			path   string
			auth   string
			body   map[string]any
		}{method: r.Method, path: r.URL.Path, auth: r.Header.Get("Authorization"), body: body})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"requestID": "req-1",
			"sandbox_id": "sb-1",
			"cpu_count": 2,
			"cpu_milli": 2000,
			"memory_mb": 1024,
			"disk_size_mb": 4096,
			"resources": {
				"cpu": {"status": "applied", "requested": 2000, "previous": 1000, "current": 2000},
				"memory": {"status": "applied", "requested": 1024, "previous": 512, "current": 1024},
				"disk": {"status": "applied", "requested": 4294967296, "previous": 2147483648, "current": 4294967296}
			}
		}`)
	}))
	defer server.Close()

	client := NewClient(Config{APIURL: server.URL, APIKey: "aglow-key"})
	defer client.Close()
	ctx := context.Background()

	resp, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{
		CPU:        Uint32Ptr(2000),
		Memory:     Uint32Ptr(1024),
		DiskSizeMB: Uint32Ptr(4096),
	})
	if err != nil {
		t.Fatalf("ResizeSandbox: %v", err)
	}
	if resp.CPUMilli != 2000 || resp.MemoryMB != 1024 || resp.DiskSizeMB == nil || *resp.DiskSizeMB != 4096 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Resources == nil || resp.Resources.CPU == nil || resp.Resources.Disk == nil {
		t.Fatalf("missing resources: %+v", resp.Resources)
	}
	if resp.Resources.CPU.Status != "applied" || resp.Resources.Disk.Status != "applied" {
		t.Fatalf("unexpected resource statuses: %+v", resp.Resources)
	}
	if resp.Resources.Disk.Current != 4294967296 {
		t.Fatalf("disk current = %d, want bytes", resp.Resources.Disk.Current)
	}

	if _, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{DiskSizeMB: Uint32Ptr(2048)}); err != nil {
		t.Fatalf("ResizeSandbox disk only: %v", err)
	}
	if _, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{CPU: Uint32Ptr(4000), RootfsSize: " 20Gi "}); err != nil {
		t.Fatalf("ResizeSandbox rootfsSize: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 3 {
		t.Fatalf("got %d requests, want 3", len(requests))
	}
	for _, req := range requests {
		if req.method != http.MethodPost || req.path != "/sandboxes/sb-1/resize" {
			t.Fatalf("unexpected request: %s %s", req.method, req.path)
		}
		if req.auth != "Bearer aglow-key" {
			t.Fatalf("auth = %q, want Bearer aglow-key", req.auth)
		}
	}
	if len(requests[0].body) != 3 || requests[0].body["cpu"] != float64(2000) ||
		requests[0].body["memory"] != float64(1024) || requests[0].body["diskSizeMB"] != float64(4096) {
		t.Fatalf("unexpected combined payload: %v", requests[0].body)
	}
	if len(requests[1].body) != 1 || requests[1].body["diskSizeMB"] != float64(2048) {
		t.Fatalf("unexpected single-dimension payload: %v", requests[1].body)
	}
	if len(requests[2].body) != 2 || requests[2].body["cpu"] != float64(4000) ||
		requests[2].body["rootfsSize"] != "20Gi" {
		t.Fatalf("unexpected rootfs payload: %v", requests[2].body)
	}
}

func TestResizeSandboxValidation(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{}`)
	}))
	defer server.Close()
	client := NewClient(Config{APIURL: server.URL})
	defer client.Close()
	ctx := context.Background()

	if _, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{}); err == nil {
		t.Fatal("expected error for empty targets")
	}
	if _, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{CPU: Uint32Ptr(0)}); err == nil {
		t.Fatal("expected error for zero cpu")
	}
	if _, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{DiskSizeMB: Uint32Ptr(0)}); err == nil {
		t.Fatal("expected error for zero disk")
	}
	if _, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{RootfsSize: "  "}); err == nil {
		t.Fatal("expected error for blank rootfsSize")
	}
	if _, err := client.ResizeSandbox(ctx, " ", ResizeOptions{CPU: Uint32Ptr(1000)}); err == nil {
		t.Fatal("expected error for empty sandbox ID")
	}
	if requests != 0 {
		t.Fatalf("validation made %d HTTP requests, want 0", requests)
	}
}

type countingTransport struct {
	mu       sync.Mutex
	requests []string
	closed   bool
}

func (t *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.mu.Lock()
	t.requests = append(t.requests, req.Method+" "+req.URL.Path)
	t.mu.Unlock()
	return http.DefaultTransport.RoundTrip(req)
}

func (t *countingTransport) CloseIdleConnections() {
	t.mu.Lock()
	t.closed = true
	t.mu.Unlock()
}

func TestResizeSandboxUsesInjectedHTTPClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/health":
			fmt.Fprint(w, `{"status":"ok"}`)
		case "/sandboxes/sb-1/resize":
			fmt.Fprint(w, `{"cpu_milli":2000}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	transport := &countingTransport{}
	client := NewClient(Config{APIURL: server.URL}, WithHTTPClient(&http.Client{Transport: transport}))
	ctx := context.Background()
	if _, err := client.Health(ctx); err != nil {
		t.Fatalf("Health: %v", err)
	}
	if _, err := client.ResizeSandbox(ctx, "sb-1", ResizeOptions{CPU: Uint32Ptr(2000)}); err != nil {
		t.Fatalf("ResizeSandbox: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	transport.mu.Lock()
	defer transport.mu.Unlock()
	if len(transport.requests) != 2 ||
		transport.requests[0] != "GET /health" ||
		transport.requests[1] != "POST /sandboxes/sb-1/resize" {
		t.Fatalf("injected transport requests = %v, want upstream Health and ResizeSandbox", transport.requests)
	}
	if !transport.closed {
		t.Fatal("Close did not close the injected client's idle connections")
	}
}

func TestResizeSandboxErrors(t *testing.T) {
	cases := []struct {
		status int
		body   string
	}{
		{status: http.StatusBadRequest, body: `{"message":"rootfs shrink is not allowed"}`},
		{status: http.StatusNotFound, body: `{"message":"sandbox not found"}`},
		{status: http.StatusConflict, body: `{"message":"sandbox is not running"}`},
		{status: http.StatusNotImplemented, body: `{"message":"resize not supported by backend"}`},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("status_%d", tc.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			client := NewClient(Config{APIURL: server.URL})
			defer client.Close()

			_, err := client.ResizeSandbox(context.Background(), "sb-1", ResizeOptions{CPU: Uint32Ptr(2000)})
			if err == nil {
				t.Fatal("expected error")
			}
			var apiErr *cubesandbox.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error type = %T, want *cubesandbox.APIError: %v", err, err)
			}
			if apiErr.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", apiErr.StatusCode, tc.status)
			}
			if !strings.Contains(apiErr.Message, "resize sandbox") {
				t.Fatalf("message = %q, want resize context", apiErr.Message)
			}
			var detail string
			_ = json.Unmarshal([]byte(tc.body), &struct {
				Message *string `json:"message"`
			}{Message: &detail})
			if detail != "" && !strings.Contains(apiErr.Message, detail) {
				t.Fatalf("message = %q, want detail %q", apiErr.Message, detail)
			}
			if tc.status == http.StatusNotFound && !errors.Is(err, cubesandbox.ErrSandboxNotFound) {
				t.Fatalf("404 should match ErrSandboxNotFound: %v", err)
			}
		})
	}
}

func TestResizeSandboxCamelCaseGatewayResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"requestID": "req-gw-1",
			"sandboxID": "sb-gw-1",
			"cpuCount": 4,
			"cpuMilli": 4000,
			"memoryMB": 4096,
			"diskSizeMB": 20480,
			"resources": {
				"cpu": {"status": "applied", "requested": 4000, "previous": 2000, "current": 4000},
				"memory": {"status": "skipped", "requested": 4096, "previous": 4096, "current": 4096}
			}
		}`)
	}))
	defer server.Close()

	client := NewClient(Config{APIURL: server.URL, APIKey: "aglow-key"})
	defer client.Close()

	resp, err := client.ResizeSandbox(context.Background(), "sb-gw-1", ResizeOptions{
		CPU:    Uint32Ptr(4000),
		Memory: Uint32Ptr(4096),
	})
	if err != nil {
		t.Fatalf("ResizeSandbox: %v", err)
	}
	if resp.RequestID != "req-gw-1" || resp.SandboxID != "sb-gw-1" {
		t.Fatalf("unexpected identifiers: %+v", resp)
	}
	if resp.CPUCount != 4 || resp.CPUMilli != 4000 || resp.MemoryMB != 4096 {
		t.Fatalf("unexpected compute fields: %+v", resp)
	}
	if resp.DiskSizeMB == nil || *resp.DiskSizeMB != 20480 {
		t.Fatalf("unexpected diskSizeMB: %+v", resp.DiskSizeMB)
	}
	if resp.Resources == nil || resp.Resources.CPU == nil || resp.Resources.Memory == nil {
		t.Fatalf("missing resources: %+v", resp.Resources)
	}
	if resp.Resources.CPU.Status != "applied" || resp.Resources.Memory.Status != "skipped" {
		t.Fatalf("unexpected resource statuses: %+v", resp.Resources)
	}
}

func TestNormalizeResizeConfigDefaultAPIURL(t *testing.T) {
	cfg := normalizeResizeConfig(Config{})
	if cfg.APIURL != core.DefaultAPIURL {
		t.Fatalf("APIURL = %q, want %q", cfg.APIURL, core.DefaultAPIURL)
	}
}
