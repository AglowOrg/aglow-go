// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

// Package billing is the aglow billing domain client. It queries the aglow
// API gateway's /openapi/v1 billing, metering, quota and tenant event
// endpoints. All gateway amount fields are returned as decimal strings to
// preserve precision.
package billing
