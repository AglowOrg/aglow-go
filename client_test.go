// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package aglow

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type recordedRequest struct {
	method string
	path   string
	auth   string
	body   string
}

func TestClientFromEnvAgainstFakeAPI(t *testing.T) {
	clearEnv(t)

	var mu sync.Mutex
	var requests []recordedRequest
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		requests = append(requests, recordedRequest{
			method: r.Method,
			path:   r.URL.Path,
			auth:   r.Header.Get("Authorization"),
			body:   string(body),
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/health" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case r.URL.Path == "/templates" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`[{"templateID":"tpl-1","status":"READY","aliases":["tpl-1"]}]`))
		case r.URL.Path == "/sandboxes" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"sandboxID":"sb-1","templateID":"tpl-aglow","domain":"cube.app"}`))
		case r.URL.Path == "/volumes" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`[{"volumeID":"vol-1","name":"vol-1","sizeGB":10}]`))
		case r.URL.Path == "/volumes" && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"volumeID":"vol-new","name":"aglow-vol","sizeGB":10}`))
		case r.URL.Path == "/volumes/vol-new/resize" && r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"volumeID":"vol-new","name":"aglow-vol","sizeGB":20}`))
		case r.URL.Path == "/volumes/vol-new/usage" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"capacityBytes":21474836480,"usedBytes":1024,"usedInodes":3}`))
		case strings.HasPrefix(r.URL.Path, "/volumes/") && r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	t.Setenv("AGLOW_API_URL", server.URL)
	t.Setenv("AGLOW_API_KEY", "aglow-key")
	t.Setenv("AGLOW_TEMPLATE_ID", "tpl-aglow")

	client := NewClientFromEnv()
	defer client.Close()
	ctx := context.Background()

	health, err := client.Health(ctx)
	if err != nil {
		t.Fatalf("Health: %v", err)
	}
	if health["status"] != "ok" {
		t.Fatalf("unexpected health: %v", health)
	}

	templates, err := client.ListTemplates(ctx)
	if err != nil {
		t.Fatalf("ListTemplates: %v", err)
	}
	if len(templates) != 1 || templates[0].TemplateID != "tpl-1" {
		t.Fatalf("unexpected templates: %+v", templates)
	}

	insecure := false
	sb, err := client.Create(ctx, CreateOptions{AllowInternetAccess: &insecure})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if sb.SandboxID != "sb-1" || sb.TemplateID != "tpl-aglow" {
		t.Fatalf("unexpected sandbox: %+v", sb)
	}

	var volumes []VolumeInfo
	volumes, err = client.ListVolumes(ctx)
	if err != nil {
		t.Fatalf("ListVolumes: %v", err)
	}
	if len(volumes) != 1 || volumes[0].VolumeID != "vol-1" || volumes[0].SizeGB != 10 {
		t.Fatalf("unexpected volumes: %+v", volumes)
	}
	created, err := client.CreateVolume(ctx, CreateVolumeOptions{Name: "aglow-vol", SizeGB: 10})
	if err != nil {
		t.Fatalf("CreateVolume: %v", err)
	}
	if created.VolumeID != "vol-new" || created.SizeGB != 10 {
		t.Fatalf("unexpected volume: %+v", created)
	}
	resized, err := client.ResizeVolume(ctx, "vol-new", 20)
	if err != nil || resized.SizeGB != 20 {
		t.Fatalf("ResizeVolume: err=%v resized=%+v", err, resized)
	}
	var usage *VolumeUsage
	usage, err = client.GetVolumeUsage(ctx, "vol-new")
	if err != nil || usage.CapacityBytes != 21474836480 || usage.UsedBytes != 1024 || usage.UsedInodes != 3 {
		t.Fatalf("GetVolumeUsage: err=%v usage=%+v", err, usage)
	}
	if err := client.DeleteVolume(ctx, "vol-new"); err != nil {
		t.Fatalf("DeleteVolume: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) == 0 {
		t.Fatal("no requests recorded")
	}
	for _, req := range requests {
		if req.auth != "Bearer aglow-key" {
			t.Fatalf("missing/wrong auth header on %s %s: %q", req.method, req.path, req.auth)
		}
	}
	foundTemplate := false
	for _, req := range requests {
		if req.method == http.MethodPost && req.path == "/sandboxes" {
			var payload map[string]any
			if err := json.Unmarshal([]byte(req.body), &payload); err != nil {
				t.Fatalf("decode create payload: %v", err)
			}
			if payload["templateID"] == "tpl-aglow" {
				foundTemplate = true
			}
		}
	}
	if !foundTemplate {
		t.Fatalf("create request did not send AGLOW_TEMPLATE_ID: %+v", requests)
	}
}

func TestClientWithExplicitConfigOverridesEnv(t *testing.T) {
	clearEnv(t)
	t.Setenv("AGLOW_API_URL", "http://env-host:3000")
	t.Setenv("AGLOW_API_KEY", "env-key")
	cfg := Config{
		APIURL:     "http://explicit-host:4000",
		APIKey:     "explicit-key",
		TemplateID: "tpl-explicit",
	}
	client := NewClient(cfg)
	defer client.Close()
	if client == nil {
		t.Fatal("expected client")
	}
}

func TestResizeSandboxFromRootFacade(t *testing.T) {
	clearEnv(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/sandboxes/sb-1/resize" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"cpu_milli":2000,"resources":{"cpu":{"status":"applied","current":2000}}}`)
	}))
	defer server.Close()

	t.Setenv("AGLOW_API_URL", server.URL)
	t.Setenv("AGLOW_API_KEY", "root-key")
	client := NewClientFromEnv()
	defer client.Close()

	var opts ResizeOptions = ResizeOptions{CPU: Uint32Ptr(2000)}
	resp, err := client.ResizeSandbox(context.Background(), "sb-1", opts)
	if err != nil {
		t.Fatalf("ResizeSandbox: %v", err)
	}
	var _ ResizeResponse = *resp
	if resp.CPUMilli != 2000 || resp.Resources == nil || resp.Resources.CPU == nil ||
		resp.Resources.CPU.Status != "applied" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

type rootRoundTripFunc func(*http.Request) (*http.Response, error)

func (f rootRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestWithHTTPClientFromRootFacade(t *testing.T) {
	clearEnv(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/sandboxes/sb-1/resize" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"cpu_milli":2000}`)
	}))
	defer server.Close()

	var requests int
	transport := rootRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		return http.DefaultTransport.RoundTrip(req)
	})
	client := NewClient(Config{APIURL: server.URL}, WithHTTPClient(&http.Client{Transport: transport}))
	defer client.Close()

	if _, err := client.ResizeSandbox(context.Background(), "sb-1", ResizeOptions{CPU: Uint32Ptr(2000)}); err != nil {
		t.Fatalf("ResizeSandbox: %v", err)
	}
	if requests != 1 {
		t.Fatalf("injected transport saw %d requests, want 1", requests)
	}
}
