// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/agloworg/aglow-go/core"
	cubesandbox "github.com/tencentcloud/CubeSandbox/sdk/go"
)

const (
	defaultResizeRequestTimeout = 30 * time.Second
	minResizeRequestTimeout     = 160 * time.Second
	maxResizeErrorBody          = 64 << 10
)

// ResizeOptions selects the target totals for Client.ResizeSandbox.
//
// CPU is in millicores and must be a positive whole number of vCPUs (multiple
// of 1000), Memory and DiskSizeMB are in MiB, and RootfsSize is a Kubernetes
// quantity string (e.g. "20Gi"). Omitted dimensions are left unchanged.
// Scale-up only: CPU and memory decreases are rejected, memory increases must
// be aligned to 128 MiB, and disk targets must be 512 MiB steps.
type ResizeOptions struct {
	CPU        *uint32 `json:"cpu,omitempty"`
	Memory     *uint32 `json:"memory,omitempty"`
	DiskSizeMB *uint32 `json:"diskSizeMB,omitempty"`
	RootfsSize string  `json:"rootfsSize,omitempty"`
}

// ResizeResponse mirrors the CubeAPI POST /sandboxes/:id/resize response.
// CPUMilli is in millicores, MemoryMB and DiskSizeMB are in MiB, and Resources
// reports per-dimension results (disk requested/previous/current in bytes).
type ResizeResponse struct {
	RequestID  string           `json:"requestID,omitempty"`
	SandboxID  string           `json:"sandbox_id,omitempty"`
	CPUCount   int              `json:"cpu_count,omitempty"`
	CPUMilli   int64            `json:"cpu_milli,omitempty"`
	MemoryMB   int64            `json:"memory_mb,omitempty"`
	DiskSizeMB *int             `json:"disk_size_mb,omitempty"`
	Resources  *ResizeResources `json:"resources,omitempty"`
}

// UnmarshalJSON accepts both CubeAPI snake_case fields and gateway camelCase
// fields (preferring snake_case when explicitly present, including zero).
func (r *ResizeResponse) UnmarshalJSON(data []byte) error {
	var raw struct {
		RequestID       string           `json:"requestID"`
		RequestIDSnake  string           `json:"request_id"`
		SandboxIDSnake  string           `json:"sandbox_id"`
		SandboxIDCamel  string           `json:"sandboxID"`
		CPUCountSnake   *int             `json:"cpu_count"`
		CPUCountCamel   *int             `json:"cpuCount"`
		CPUMilliSnake   *int64           `json:"cpu_milli"`
		CPUMilliCamel   *int64           `json:"cpuMilli"`
		MemoryMBSnake   *int64           `json:"memory_mb"`
		MemoryMBCamel   *int64           `json:"memoryMB"`
		DiskSizeMBSnake *int             `json:"disk_size_mb"`
		DiskSizeMBCamel *int             `json:"diskSizeMB"`
		Resources       *ResizeResources `json:"resources"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*r = ResizeResponse{
		Resources: raw.Resources,
	}
	if raw.RequestID != "" {
		r.RequestID = raw.RequestID
	} else {
		r.RequestID = raw.RequestIDSnake
	}
	if raw.SandboxIDSnake != "" {
		r.SandboxID = raw.SandboxIDSnake
	} else {
		r.SandboxID = raw.SandboxIDCamel
	}
	if raw.CPUCountSnake != nil {
		r.CPUCount = *raw.CPUCountSnake
	} else if raw.CPUCountCamel != nil {
		r.CPUCount = *raw.CPUCountCamel
	}
	if raw.CPUMilliSnake != nil {
		r.CPUMilli = *raw.CPUMilliSnake
	} else if raw.CPUMilliCamel != nil {
		r.CPUMilli = *raw.CPUMilliCamel
	}
	if raw.MemoryMBSnake != nil {
		r.MemoryMB = *raw.MemoryMBSnake
	} else if raw.MemoryMBCamel != nil {
		r.MemoryMB = *raw.MemoryMBCamel
	}
	if raw.DiskSizeMBSnake != nil {
		v := *raw.DiskSizeMBSnake
		r.DiskSizeMB = &v
	} else if raw.DiskSizeMBCamel != nil {
		v := *raw.DiskSizeMBCamel
		r.DiskSizeMB = &v
	}
	return nil
}

// ResizeResources carries the per-dimension resize outcomes.
type ResizeResources struct {
	CPU    *ResizeResource `json:"cpu,omitempty"`
	Memory *ResizeResource `json:"memory,omitempty"`
	Disk   *ResizeResource `json:"disk,omitempty"`
}

// ResizeResource describes one dimension's outcome. Requested, Previous and
// Current use that dimension's unit: millicores for CPU, MiB for Memory, and
// bytes for Disk.
type ResizeResource struct {
	Status    string `json:"status,omitempty"`
	Requested int64  `json:"requested,omitempty"`
	Previous  int64  `json:"previous,omitempty"`
	Current   int64  `json:"current,omitempty"`
	Message   string `json:"message,omitempty"`
}

func normalizeResizeConfig(cfg Config) Config {
	cfg.APIURL = strings.TrimRight(strings.TrimSpace(cfg.APIURL), "/")
	if cfg.APIURL == "" {
		cfg.APIURL = core.DefaultAPIURL
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = defaultResizeRequestTimeout
	}
	return cfg
}

// ResizeSandbox scales a running sandbox's CPU, memory and/or writable rootfs
// disk in place via POST /sandboxes/:id/resize.
//
// It talks to CubeAPI directly with the client's HTTP client (including one
// injected via WithHTTPClient) so the wrapper does not depend on the installed
// upstream Go SDK version exposing Resize. Errors wrap
// cubesandbox.ErrSandboxNotFound (404) or are *cubesandbox.APIError values for
// 400/409/501 and other failures.
func (c *Client) ResizeSandbox(ctx context.Context, sandboxID string, opts ResizeOptions) (*ResizeResponse, error) {
	if c == nil || c.Client == nil {
		return nil, fmt.Errorf("aglow: nil sandbox client")
	}
	sandboxID = strings.TrimSpace(sandboxID)
	if sandboxID == "" {
		return nil, fmt.Errorf("aglow: sandbox ID is required")
	}
	if opts.CPU == nil && opts.Memory == nil && opts.DiskSizeMB == nil && strings.TrimSpace(opts.RootfsSize) == "" {
		return nil, fmt.Errorf("aglow: at least one resize target is required")
	}
	if (opts.CPU != nil && *opts.CPU == 0) ||
		(opts.Memory != nil && *opts.Memory == 0) ||
		(opts.DiskSizeMB != nil && *opts.DiskSizeMB == 0) {
		return nil, fmt.Errorf("aglow: resize targets must be positive")
	}
	payload := map[string]any{}
	if opts.CPU != nil {
		payload["cpu"] = *opts.CPU
	}
	if opts.Memory != nil {
		payload["memory"] = *opts.Memory
	}
	if opts.DiskSizeMB != nil {
		payload["diskSizeMB"] = *opts.DiskSizeMB
	}
	if opts.RootfsSize != "" {
		rootfs := strings.TrimSpace(opts.RootfsSize)
		if rootfs == "" {
			return nil, fmt.Errorf("aglow: rootfsSize must not be empty")
		}
		payload["rootfsSize"] = rootfs
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	timeout := c.config.RequestTimeout
	if timeout < minResizeRequestTimeout {
		timeout = minResizeRequestTimeout
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	endpoint := c.config.APIURL + "/sandboxes/" + url.PathEscape(sandboxID) + "/resize"
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}
	httpClient := c.httpClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resizeErrorFromResponse(resp, sandboxID)
	}
	var out ResizeResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("aglow: decode resize response: %w", err)
	}
	return &out, nil
}

func resizeErrorFromResponse(resp *http.Response, sandboxID string) error {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResizeErrorBody))
	if err != nil {
		body = nil
	}
	detail := strings.TrimSpace(string(body))
	if detail != "" {
		var parsed map[string]any
		if err := json.Unmarshal(body, &parsed); err == nil {
			for _, key := range []string{"message", "detail"} {
				if value, ok := parsed[key].(string); ok && strings.TrimSpace(value) != "" {
					detail = strings.TrimSpace(value)
					break
				}
			}
		}
	} else {
		detail = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	kind := "api"
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		kind = "authentication"
	case http.StatusNotFound:
		kind = "sandbox_not_found"
	}
	return &cubesandbox.APIError{
		StatusCode: resp.StatusCode,
		Message:    fmt.Sprintf("resize sandbox %q failed: %s", sandboxID, detail),
		Kind:       kind,
	}
}
