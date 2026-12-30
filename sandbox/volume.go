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
	"regexp"
	"strings"
	"unicode/utf8"

	cubesandbox "github.com/tencentcloud/CubeSandbox/sdk/go"
)

const (
	maxVolumeErrorBody = 64 << 10
)

var volumeNameRE = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// VolumeInfo describes a persistent volume with an optional hard capacity quota.
type VolumeInfo struct {
	VolumeID string `json:"volumeID"`
	Name     string `json:"name"`
	// Token is a data-plane credential: String/GoString mask it.
	Token string `json:"token"`
	// SizeGB is the optional hard capacity quota in GiB (0 means unlimited / unset).
	SizeGB int64 `json:"sizeGB,omitempty"`
}

func (v VolumeInfo) String() string {
	token := ""
	if v.Token != "" {
		token = "***"
	}
	return fmt.Sprintf("VolumeInfo{VolumeID:%q Name:%q Token:%q SizeGB:%d}", v.VolumeID, v.Name, token, v.SizeGB)
}

func (v VolumeInfo) GoString() string {
	return v.String()
}

// VolumeUsage describes the quota and actual usage of a volume.
type VolumeUsage struct {
	CapacityBytes int64 `json:"capacityBytes"`
	UsedBytes     int64 `json:"usedBytes"`
	UsedInodes    int64 `json:"usedInodes"`
}

// CreateVolumeOptions configures Client.CreateVolume.
type CreateVolumeOptions struct {
	Name   string
	Driver string
	// SizeGB optionally requests a hard capacity quota in GiB (0 means unset).
	SizeGB int64
}

// CreateVolumeWithPrivateDataOptions configures Client.CreateVolumeWithPrivateData.
type CreateVolumeWithPrivateDataOptions struct {
	Name        string
	Driver      string
	PrivateData string
	// SizeGB optionally requests a hard capacity quota in GiB (0 means unset).
	SizeGB int64
}

func validateVolumeName(name string) error {
	if name == "" {
		return nil
	}
	if len(name) > MaxVolumeNameLen {
		return fmt.Errorf("volume name must be at most %d characters, got %d", MaxVolumeNameLen, len(name))
	}
	if !volumeNameRE.MatchString(name) {
		return fmt.Errorf("volume name must match ^[a-zA-Z0-9_-]+$, got %q", name)
	}
	return nil
}

func validateVolumeID(volumeID string) error {
	if volumeID == "" {
		return fmt.Errorf("volumeID must be a non-empty string")
	}
	if !volumeNameRE.MatchString(volumeID) {
		return fmt.Errorf("volumeID must match ^[a-zA-Z0-9_-]+$, got %q", volumeID)
	}
	return nil
}

func validatePrivateData(privateData string) error {
	if !utf8.ValidString(privateData) {
		return fmt.Errorf("private_data must be valid UTF-8")
	}
	if len(privateData) > MaxVolumePrivateDataLen {
		return fmt.Errorf("private_data exceeds max length %d", MaxVolumePrivateDataLen)
	}
	if strings.ContainsRune(privateData, 0) {
		return fmt.Errorf("private_data must not contain NUL")
	}
	for _, r := range privateData {
		if r > 0xFFFF {
			return fmt.Errorf("private_data must not contain characters outside the BMP")
		}
	}
	return nil
}

// CreateVolume creates a new persistent volume via POST /volumes.
func (c *Client) CreateVolume(ctx context.Context, opts CreateVolumeOptions) (*VolumeInfo, error) {
	return c.createVolumeRequest(ctx, opts.Name, opts.Driver, nil, opts.SizeGB)
}

// CreateVolumeWithPrivateData creates a persistent volume via POST /v2/volumes.
func (c *Client) CreateVolumeWithPrivateData(ctx context.Context, opts CreateVolumeWithPrivateDataOptions) (*VolumeInfo, error) {
	if err := validatePrivateData(opts.PrivateData); err != nil {
		return nil, err
	}
	return c.createVolumeRequest(ctx, opts.Name, opts.Driver, &opts.PrivateData, opts.SizeGB)
}

func (c *Client) createVolumeRequest(ctx context.Context, name, driver string, privateData *string, sizeGB int64) (*VolumeInfo, error) {
	if err := validateVolumeName(name); err != nil {
		return nil, err
	}
	if sizeGB < 0 {
		return nil, fmt.Errorf("aglow: sizeGB must be non-negative, got %d", sizeGB)
	}
	payload := map[string]any{"name": name}
	if driver != "" {
		payload["driver"] = driver
	}
	if sizeGB > 0 {
		payload["sizeGB"] = sizeGB
	}
	path := "/volumes"
	if privateData != nil {
		path = "/v2/volumes"
		payload["private_data"] = *privateData
	}
	var out VolumeInfo
	if err := c.doVolumeJSON(ctx, http.MethodPost, path, payload, &out, "create", "", http.StatusOK, http.StatusCreated); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListVolumes lists all persistent volumes via GET /volumes.
func (c *Client) ListVolumes(ctx context.Context) ([]VolumeInfo, error) {
	var raw json.RawMessage
	if err := c.doVolumeJSON(ctx, http.MethodGet, "/volumes", nil, &raw, "list", "", http.StatusOK); err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []VolumeInfo{}, nil
	}
	if trimmed[0] == '[' {
		var items []VolumeInfo
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, fmt.Errorf("aglow: decode volumes response: %w", err)
		}
		return items, nil
	}
	var envelope struct {
		Volumes []VolumeInfo `json:"volumes"`
		Items   []VolumeInfo `json:"items"`
	}
	if err := json.Unmarshal(trimmed, &envelope); err != nil {
		return nil, fmt.Errorf("aglow: decode volumes response: %w", err)
	}
	if envelope.Volumes != nil {
		return envelope.Volumes, nil
	}
	if envelope.Items != nil {
		return envelope.Items, nil
	}
	return []VolumeInfo{}, nil
}

// GetVolume fetches metadata for a single volume via GET /volumes/{volumeID}.
func (c *Client) GetVolume(ctx context.Context, volumeID string) (*VolumeInfo, error) {
	if err := validateVolumeID(volumeID); err != nil {
		return nil, err
	}
	var out VolumeInfo
	if err := c.doVolumeJSON(ctx, http.MethodGet, "/volumes/"+url.PathEscape(volumeID), nil, &out, "get", volumeID, http.StatusOK); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResizeVolume expands a volume's hard capacity quota online via
// POST /volumes/{volumeID}/resize. Only upward expansion is supported.
func (c *Client) ResizeVolume(ctx context.Context, volumeID string, sizeGB int64) (*VolumeInfo, error) {
	if err := validateVolumeID(volumeID); err != nil {
		return nil, err
	}
	if sizeGB <= 0 {
		return nil, fmt.Errorf("aglow: sizeGB must be greater than 0, got %d", sizeGB)
	}
	var out VolumeInfo
	if err := c.doVolumeJSON(ctx, http.MethodPost, "/volumes/"+url.PathEscape(volumeID)+"/resize", map[string]any{"sizeGB": sizeGB}, &out, "resize", volumeID, http.StatusOK); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetVolumeUsage queries a volume's quota and actual usage via
// GET /volumes/{volumeID}/usage.
func (c *Client) GetVolumeUsage(ctx context.Context, volumeID string) (*VolumeUsage, error) {
	if err := validateVolumeID(volumeID); err != nil {
		return nil, err
	}
	var out VolumeUsage
	if err := c.doVolumeJSON(ctx, http.MethodGet, "/volumes/"+url.PathEscape(volumeID)+"/usage", nil, &out, "get usage for", volumeID, http.StatusOK); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) doVolumeJSON(
	ctx context.Context,
	method, path string,
	payload any,
	out any,
	action, volumeID string,
	expectedStatuses ...int,
) error {
	if c == nil || c.Client == nil {
		return fmt.Errorf("aglow: nil sandbox client")
	}
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(raw)
	}
	timeout := c.config.RequestTimeout
	if timeout <= 0 {
		timeout = defaultResizeRequestTimeout
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	endpoint := c.config.APIURL + path
	req, err := http.NewRequestWithContext(reqCtx, method, endpoint, bodyReader)
	if err != nil {
		return err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}
	httpClient := c.httpClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	matched := false
	for _, status := range expectedStatuses {
		if resp.StatusCode == status {
			matched = true
			break
		}
	}
	if !matched {
		return volumeErrorFromResponse(resp, action, volumeID)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("aglow: decode %s volume response: %w", action, err)
	}
	return nil
}

func volumeErrorFromResponse(resp *http.Response, action, volumeID string) error {
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxVolumeErrorBody))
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
		if volumeID != "" {
			kind = "volume_not_found"
		}
	}
	target := ""
	if volumeID != "" {
		target = fmt.Sprintf(" %q", volumeID)
	}
	return &cubesandbox.APIError{
		StatusCode: resp.StatusCode,
		Message:    fmt.Sprintf("%s volume%s failed: %s", action, target, detail),
		Kind:       kind,
	}
}
