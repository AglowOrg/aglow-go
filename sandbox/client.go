// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package sandbox

import (
	"net/http"

	"github.com/agloworg/aglow-go/core"
	cubesandbox "github.com/tencentcloud/CubeSandbox/sdk/go"
)

// Config mirrors the shared aglow configuration.
type Config = core.Config

type clientOptions struct {
	httpClient *http.Client
}

// ClientOption configures an aglow sandbox client.
type ClientOption func(*clientOptions)

// WithHTTPClient injects the HTTP client used by both upstream SDK calls and
// ResizeSandbox. Client.Close also closes that client's idle connections.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(options *clientOptions) {
		if httpClient != nil {
			options.httpClient = httpClient
		}
	}
}

// Client wraps the upstream client for the sandbox domain.
type Client struct {
	*cubesandbox.Client
	config     Config
	httpClient *http.Client
}

// NewClient creates an aglow sandbox client from an explicit Config.
func NewClient(config Config, opts ...ClientOption) *Client {
	options := &clientOptions{}
	for _, opt := range opts {
		if opt != nil {
			opt(options)
		}
	}
	upstreamOpts := make([]cubesandbox.ClientOption, 0, 1)
	if options.httpClient != nil {
		upstreamOpts = append(upstreamOpts, cubesandbox.WithHTTPClient(options.httpClient))
	}
	httpClient := options.httpClient
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{
		Client:     cubesandbox.NewClient(config, upstreamOpts...),
		config:     normalizeResizeConfig(config),
		httpClient: httpClient,
	}
}

// NewClientFromEnv creates an aglow sandbox client using AGLOW_* / CUBE_* /
// E2B_* environment variables.
func NewClientFromEnv(opts ...ClientOption) *Client {
	return NewClient(core.NewConfigFromEnv(), opts...)
}

// Close releases idle HTTP connections held by the upstream client and the
// client used by ResizeSandbox. It does not pause or kill remote sandboxes.
func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	var err error
	if c.Client != nil {
		err = c.Client.Close()
	}
	if c.httpClient != nil {
		c.httpClient.CloseIdleConnections()
	}
	return err
}
