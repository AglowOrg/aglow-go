// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

// Package core contains shared aglow SDK configuration and primitives reused
// by every business domain.
package core

import (
	"os"
	"strconv"
	"strings"
	"time"

	cubesandbox "github.com/tencentcloud/CubeSandbox/sdk/go"
)

const (
	// DefaultAPIURL is the local aglow API gateway default used when no API
	// URL is configured. The SDK is a client-side interface and always talks
	// to the gateway, never to the underlying runtime service directly.
	DefaultAPIURL         = "http://127.0.0.1:8080"
	defaultProxyPortHTTP  = 80
	defaultSandboxDomain  = "cube.app"
	defaultSandboxTimeout = 300 * time.Second
	defaultRequestTimeout = 30 * time.Second
)

// Config mirrors the upstream SDK configuration.
type Config = cubesandbox.Config

// ClientOption mirrors the upstream client option type.
type ClientOption = cubesandbox.ClientOption

// NewConfigFromEnv builds Config from AGLOW_* first, then upstream CUBE_*
// and E2B_* compatibility variables.
func NewConfigFromEnv() Config {
	cfg := Config{
		APIURL:         firstEnv("AGLOW_API_URL", "CUBE_API_URL", "E2B_API_URL"),
		APIKey:         firstEnv("AGLOW_API_KEY", "CUBE_API_KEY", "E2B_API_KEY"),
		TemplateID:     firstEnv("AGLOW_TEMPLATE_ID", "CUBE_TEMPLATE_ID"),
		MCPTemplateID:  firstEnv("AGLOW_MCP_TEMPLATE_ID", "CUBE_MCP_TEMPLATE_ID"),
		ProxyNodeIP:    firstEnv("AGLOW_PROXY_NODE_IP", "CUBE_PROXY_NODE_IP"),
		ProxyPortHTTP:  parseIntEnv(firstEnv("AGLOW_PROXY_PORT_HTTP", "CUBE_PROXY_PORT_HTTP"), defaultProxyPortHTTP),
		ProxyScheme:    firstEnv("AGLOW_PROXY_SCHEME", "CUBE_PROXY_SCHEME"),
		SandboxDomain:  firstEnv("AGLOW_SANDBOX_DOMAIN", "CUBE_SANDBOX_DOMAIN"),
		Timeout:        parseDurationEnv(firstEnv("AGLOW_TIMEOUT", "CUBE_TIMEOUT"), defaultSandboxTimeout),
		RequestTimeout: parseDurationEnv(firstEnv("AGLOW_REQUEST_TIMEOUT", "CUBE_REQUEST_TIMEOUT"), defaultRequestTimeout),
	}
	return normalizeConfig(cfg)
}

func normalizeConfig(cfg Config) Config {
	cfg.APIURL = strings.TrimRight(strings.TrimSpace(cfg.APIURL), "/")
	if cfg.APIURL == "" {
		cfg.APIURL = DefaultAPIURL
	}
	cfg.MCPTemplateID = strings.TrimSpace(cfg.MCPTemplateID)
	if cfg.MCPTemplateID == "" {
		cfg.MCPTemplateID = cubesandbox.DefaultMCPTemplateID
	}
	cfg.SandboxDomain = strings.TrimSpace(cfg.SandboxDomain)
	if cfg.SandboxDomain == "" {
		cfg.SandboxDomain = defaultSandboxDomain
	}
	if cfg.ProxyPortHTTP <= 0 {
		cfg.ProxyPortHTTP = defaultProxyPortHTTP
	}
	cfg.ProxyScheme = normalizeProxyScheme(cfg.ProxyScheme, cfg.ProxyPortHTTP)
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultSandboxTimeout
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = defaultRequestTimeout
	}
	return cfg
}

func normalizeProxyScheme(scheme string, port int) string {
	normalized := strings.ToLower(strings.TrimSpace(scheme))
	switch normalized {
	case "http", "https":
		return normalized
	}
	if port == 443 {
		return "https"
	}
	return "http"
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func parseIntEnv(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 || parsed > 65535 {
		return fallback
	}
	return parsed
}

func parseDurationEnv(value string, fallback time.Duration) time.Duration {
	if value == "" {
		return fallback
	}
	if parsed, err := time.ParseDuration(value); err == nil && parsed > 0 {
		return parsed
	}
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds * float64(time.Second))
}
