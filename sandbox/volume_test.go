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
)

type recordedVolumeReq struct {
	method string
	path   string
	auth   string
	body   string
}

func TestVolumeCreateListGetResizeUsage(t *testing.T) {
	var mu sync.Mutex
	var reqs []recordedVolumeReq

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		reqs = append(reqs, recordedVolumeReq{
			method: r.Method,
			path:   r.URL.Path,
			auth:   r.Header.Get("Authorization"),
			body:   string(body),
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case (r.URL.Path == "/volumes" || r.URL.Path == "/v2/volumes") && r.Method == http.MethodPost:
			var in map[string]any
			_ = json.Unmarshal(body, &in)
			out := map[string]any{
				"volumeID": in["name"],
				"name":     in["name"],
				"token":    "tok-secret",
			}
			if s, ok := in["sizeGB"]; ok {
				out["sizeGB"] = s
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(out)
		case r.URL.Path == "/volumes" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`[{"volumeID":"vol-1","name":"vol-1","sizeGB":10},{"volumeID":"vol-2","name":"vol-2","sizeGB":0}]`))
		case r.URL.Path == "/volumes/vol-1" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"volumeID":"vol-1","name":"vol-1","token":"tok-1","sizeGB":10}`))
		case r.URL.Path == "/volumes/vol-1/resize" && r.Method == http.MethodPost:
			var in map[string]any
			_ = json.Unmarshal(body, &in)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"volumeID": "vol-1",
				"name":     "vol-1",
				"token":    "tok-1",
				"sizeGB":   in["sizeGB"],
			})
		case r.URL.Path == "/volumes/vol-1/usage" && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"capacityBytes":10737418240,"usedBytes":4096,"usedInodes":7}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"volume not found"}`))
		}
	}))
	defer srv.Close()

	client := NewClient(Config{APIURL: srv.URL, APIKey: "vol-key"})
	defer client.Close()
	ctx := context.Background()

	created, err := client.CreateVolume(ctx, CreateVolumeOptions{Name: "vol-1", Driver: "juicefs", SizeGB: 10})
	if err != nil {
		t.Fatalf("CreateVolume: %v", err)
	}
	if created.SizeGB != 10 || created.Token != "tok-secret" {
		t.Fatalf("unexpected created volume: %+v", created)
	}
	if strings.Contains(created.String(), "tok-secret") {
		t.Fatalf("VolumeInfo.String leaked token: %s", created.String())
	}

	plain, err := client.CreateVolume(ctx, CreateVolumeOptions{Name: "vol-plain"})
	if err != nil {
		t.Fatalf("CreateVolume plain: %v", err)
	}
	if plain.SizeGB != 0 {
		t.Fatalf("expected SizeGB=0, got %d", plain.SizeGB)
	}
	if strings.Contains(reqs[1].body, "sizeGB") {
		t.Fatalf("plain CreateVolume must omit sizeGB, got %s", reqs[1].body)
	}

	v2, err := client.CreateVolumeWithPrivateData(ctx, CreateVolumeWithPrivateDataOptions{
		Name:        "vol-v2",
		Driver:      "juicefs",
		PrivateData: "tenant=abc",
		SizeGB:      8,
	})
	if err != nil {
		t.Fatalf("CreateVolumeWithPrivateData: %v", err)
	}
	if v2.SizeGB != 8 || reqs[2].path != "/v2/volumes" {
		t.Fatalf("unexpected v2 create: vol=%+v req=%+v", v2, reqs[2])
	}

	list, err := client.ListVolumes(ctx)
	if err != nil || len(list) != 2 || list[0].SizeGB != 10 || list[1].SizeGB != 0 {
		t.Fatalf("ListVolumes: err=%v list=%+v", err, list)
	}

	got, err := client.GetVolume(ctx, "vol-1")
	if err != nil || got.SizeGB != 10 || got.Token != "tok-1" {
		t.Fatalf("GetVolume: err=%v got=%+v", err, got)
	}

	resized, err := client.ResizeVolume(ctx, "vol-1", 20)
	if err != nil || resized.SizeGB != 20 {
		t.Fatalf("ResizeVolume: err=%v resized=%+v", err, resized)
	}

	usage, err := client.GetVolumeUsage(ctx, "vol-1")
	if err != nil || usage.CapacityBytes != 10737418240 || usage.UsedBytes != 4096 || usage.UsedInodes != 7 {
		t.Fatalf("GetVolumeUsage: err=%v usage=%+v", err, usage)
	}

	for _, req := range reqs {
		if req.auth != "Bearer vol-key" {
			t.Fatalf("missing bearer auth on %s %s: %q", req.method, req.path, req.auth)
		}
	}
}

func TestVolumeValidationBeforeHTTP(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := NewClient(Config{APIURL: srv.URL})
	defer client.Close()
	ctx := context.Background()

	if _, err := client.CreateVolume(ctx, CreateVolumeOptions{Name: "vol-1", SizeGB: -1}); err == nil {
		t.Fatal("expected error for negative SizeGB on CreateVolume")
	}
	if _, err := client.ResizeVolume(ctx, "vol-1", 0); err == nil {
		t.Fatal("expected error for zero sizeGB on ResizeVolume")
	}
	if _, err := client.ResizeVolume(ctx, "vol-1", -5); err == nil {
		t.Fatal("expected error for negative sizeGB on ResizeVolume")
	}
	for _, badID := range []string{"", "../other", "vol/1"} {
		if _, err := client.ResizeVolume(ctx, badID, 10); err == nil {
			t.Fatalf("expected error for invalid volumeID %q on ResizeVolume", badID)
		}
		if _, err := client.GetVolumeUsage(ctx, badID); err == nil {
			t.Fatalf("expected error for invalid volumeID %q on GetVolumeUsage", badID)
		}
	}
	if called {
		t.Fatal("validation failures must not issue HTTP requests")
	}
}

func TestVolumeErrorMapping(t *testing.T) {
	cases := []struct {
		status  int
		message string
		target  error
	}{
		{http.StatusBadRequest, "volume shrink is not allowed", nil},
		{http.StatusUnauthorized, "unauthorized", ErrAuthentication},
		{http.StatusForbidden, "forbidden", ErrAuthentication},
		{http.StatusNotFound, "volume vol-1 not found", ErrVolumeNotFound},
		{http.StatusConflict, "volume is deleting", nil},
		{http.StatusNotImplemented, "driver does not support quota", nil},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("status_%d", tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_ = json.NewEncoder(w).Encode(map[string]string{"message": tc.message})
			}))
			defer srv.Close()

			client := NewClient(Config{APIURL: srv.URL})
			defer client.Close()

			for _, err := range []error{
				func() error { _, e := client.ResizeVolume(context.Background(), "vol-1", 4); return e }(),
				func() error { _, e := client.GetVolumeUsage(context.Background(), "vol-1"); return e }(),
			} {
				if err == nil {
					t.Fatal("expected error")
				}
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
					t.Fatalf("expected APIError status %d, got %T %v", tc.status, err, err)
				}
				if !strings.Contains(apiErr.Message, tc.message) {
					t.Fatalf("expected message containing %q, got %q", tc.message, apiErr.Message)
				}
				if tc.target != nil && !errors.Is(err, tc.target) {
					t.Fatalf("expected errors.Is(..., %v), got %v", tc.target, err)
				}
			}
		})
	}
}
