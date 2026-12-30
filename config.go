// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package aglow

import (
	"github.com/agloworg/aglow-go/core"
	"github.com/agloworg/aglow-go/sandbox"
)

// Config mirrors the shared aglow configuration.
type Config = core.Config

// ClientOption configures the sandbox client (for example WithHTTPClient).
type ClientOption = sandbox.ClientOption

// Client is the aglow client for the sandbox domain. The package-level
// functions below delegate to github.com/agloworg/aglow-go/sandbox.
type Client = sandbox.Client

// NewClient creates an aglow client from an explicit Config.
func NewClient(config Config, opts ...ClientOption) *Client {
	return sandbox.NewClient(config, opts...)
}

// NewClientFromEnv creates an aglow client using AGLOW_* / CUBE_* / E2B_*
// environment variables.
func NewClientFromEnv(opts ...ClientOption) *Client {
	return sandbox.NewClientFromEnv(opts...)
}

// NewConfigFromEnv builds Config from AGLOW_* first, then upstream CUBE_*
// and E2B_* compatibility variables.
func NewConfigFromEnv() Config {
	return core.NewConfigFromEnv()
}

// WithHTTPClient injects an HTTP client shared by upstream calls and resize.
var WithHTTPClient = sandbox.WithHTTPClient
