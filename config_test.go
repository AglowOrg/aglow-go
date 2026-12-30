// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package aglow

import (
	"testing"
	"time"
)

var envNames = []string{
	"AGLOW_API_URL", "AGLOW_API_KEY", "AGLOW_TEMPLATE_ID",
	"AGLOW_MCP_TEMPLATE_ID", "AGLOW_PROXY_NODE_IP", "AGLOW_PROXY_PORT_HTTP",
	"AGLOW_PROXY_SCHEME", "AGLOW_SANDBOX_DOMAIN", "AGLOW_TIMEOUT",
	"AGLOW_REQUEST_TIMEOUT", "CUBE_API_URL", "CUBE_API_KEY",
	"CUBE_TEMPLATE_ID", "CUBE_MCP_TEMPLATE_ID", "CUBE_PROXY_NODE_IP",
	"CUBE_PROXY_PORT_HTTP", "CUBE_PROXY_SCHEME", "CUBE_SANDBOX_DOMAIN",
	"CUBE_TIMEOUT", "CUBE_REQUEST_TIMEOUT", "E2B_API_URL", "E2B_API_KEY",
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, name := range envNames {
		t.Setenv(name, "")
	}
}

func TestConfigDefaults(t *testing.T) {
	clearEnv(t)
	cfg := NewConfigFromEnv()
	if cfg.APIURL != "http://127.0.0.1:8080" {
		t.Fatalf("APIURL = %q", cfg.APIURL)
	}
	if cfg.APIKey != "" {
		t.Fatalf("APIKey = %q", cfg.APIKey)
	}
	if cfg.MCPTemplateID != DefaultMCPTemplateID {
		t.Fatalf("MCPTemplateID = %q", cfg.MCPTemplateID)
	}
	if cfg.ProxyPortHTTP != 80 || cfg.ProxyScheme != "http" {
		t.Fatalf("proxy = %d %q", cfg.ProxyPortHTTP, cfg.ProxyScheme)
	}
	if cfg.SandboxDomain != "cube.app" {
		t.Fatalf("SandboxDomain = %q", cfg.SandboxDomain)
	}
	if cfg.Timeout != 300*time.Second || cfg.RequestTimeout != 30*time.Second {
		t.Fatalf("timeouts = %v %v", cfg.Timeout, cfg.RequestTimeout)
	}
}

func TestConfigPrecedence(t *testing.T) {
	clearEnv(t)
	t.Setenv("E2B_API_URL", "http://e2b:3000")
	t.Setenv("E2B_API_KEY", "e2b-key")
	t.Setenv("CUBE_API_URL", "http://cube:3000/")
	t.Setenv("CUBE_API_KEY", "cube-key")
	t.Setenv("CUBE_TEMPLATE_ID", "tpl-cube")
	t.Setenv("CUBE_PROXY_NODE_IP", "10.0.0.1")
	t.Setenv("CUBE_PROXY_PORT_HTTP", "8080")
	t.Setenv("CUBE_SANDBOX_DOMAIN", "cube.test")
	t.Setenv("CUBE_TIMEOUT", "60")

	cfg := NewConfigFromEnv()
	if cfg.APIURL != "http://cube:3000" || cfg.APIKey != "cube-key" {
		t.Fatalf("unexpected CUBE config: %+v", cfg)
	}
	if cfg.TemplateID != "tpl-cube" || cfg.ProxyNodeIP != "10.0.0.1" || cfg.ProxyPortHTTP != 8080 {
		t.Fatalf("unexpected fallback fields: %+v", cfg)
	}
	if cfg.SandboxDomain != "cube.test" || cfg.Timeout != 60*time.Second {
		t.Fatalf("unexpected domain/timeout: %+v", cfg)
	}

	t.Setenv("AGLOW_API_URL", "http://aglow:4000/")
	t.Setenv("AGLOW_API_KEY", "aglow-key")
	t.Setenv("AGLOW_TEMPLATE_ID", "tpl-aglow")
	t.Setenv("AGLOW_MCP_TEMPLATE_ID", "tpl-mcp")
	t.Setenv("AGLOW_PROXY_NODE_IP", "10.0.0.2")
	t.Setenv("AGLOW_PROXY_PORT_HTTP", "9090")
	t.Setenv("AGLOW_PROXY_SCHEME", "https")
	t.Setenv("AGLOW_SANDBOX_DOMAIN", "aglow.test")
	t.Setenv("AGLOW_TIMEOUT", "45s")
	t.Setenv("AGLOW_REQUEST_TIMEOUT", "15")

	cfg = NewConfigFromEnv()
	if cfg.APIURL != "http://aglow:4000" || cfg.APIKey != "aglow-key" {
		t.Fatalf("AGLOW_* should take precedence: %+v", cfg)
	}
	if cfg.TemplateID != "tpl-aglow" || cfg.MCPTemplateID != "tpl-mcp" {
		t.Fatalf("unexpected template fields: %+v", cfg)
	}
	if cfg.ProxyNodeIP != "10.0.0.2" || cfg.ProxyPortHTTP != 9090 || cfg.ProxyScheme != "https" {
		t.Fatalf("unexpected proxy fields: %+v", cfg)
	}
	if cfg.SandboxDomain != "aglow.test" || cfg.Timeout != 45*time.Second || cfg.RequestTimeout != 15*time.Second {
		t.Fatalf("unexpected domain/timeout: %+v", cfg)
	}
}

func TestConfigE2BFallback(t *testing.T) {
	clearEnv(t)
	t.Setenv("E2B_API_URL", "http://e2b:3000")
	t.Setenv("E2B_API_KEY", "e2b-key")
	cfg := NewConfigFromEnv()
	if cfg.APIURL != "http://e2b:3000" || cfg.APIKey != "e2b-key" {
		t.Fatalf("unexpected E2B fallback: %+v", cfg)
	}
}

func TestConfigProxySchemeAndPort(t *testing.T) {
	clearEnv(t)
	t.Setenv("AGLOW_PROXY_PORT_HTTP", "443")
	if cfg := NewConfigFromEnv(); cfg.ProxyScheme != "https" {
		t.Fatalf("port 443 should default scheme https, got %q", cfg.ProxyScheme)
	}
	t.Setenv("AGLOW_PROXY_PORT_HTTP", "nope")
	if cfg := NewConfigFromEnv(); cfg.ProxyPortHTTP != 80 {
		t.Fatalf("invalid port should fall back to 80, got %d", cfg.ProxyPortHTTP)
	}
}
