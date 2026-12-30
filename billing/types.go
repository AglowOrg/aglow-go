// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package billing

import "time"

// BreakdownRow is one SKU line in a billing overview.
type BreakdownRow struct {
	SkuCode string `json:"skuCode"`
	Label   string `json:"label"`
	Usage   string `json:"usage"`
	Amount  string `json:"amount"`
}

// Overview is the tenant billing overview for one bill month.
type Overview struct {
	BillMonth      string         `json:"billMonth"`
	CreditLimit    string         `json:"creditLimit"`
	MTD            string         `json:"mtd"`
	Unpaid         string         `json:"unpaid"`
	Occupied       string         `json:"occupied"`
	Remaining      string         `json:"remaining"`
	UsagePct       float64        `json:"usagePct"`
	AlertThreshold int            `json:"alertThreshold"`
	Breakdown      []BreakdownRow `json:"breakdown"`
}

// Settlement is one monthly bill/settlement record.
type Settlement struct {
	ID             string     `json:"id"`
	BillMonth      string     `json:"billMonth"`
	TenantID       string     `json:"tenantId"`
	TenantName     string     `json:"tenantName,omitempty"`
	InvoiceID      string     `json:"invoiceId"`
	InvoiceAmount  string     `json:"invoiceAmount"`
	Status         string     `json:"status"`
	WireRef        string     `json:"wireRef,omitempty"`
	InvoiceNo      string     `json:"invoiceNo,omitempty"`
	SettledBy      string     `json:"settledBy,omitempty"`
	SettledAt      *time.Time `json:"settledAt,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	Period         string     `json:"period"`
	AccruingAmount *string    `json:"accruingAmount,omitempty"`
}

// UsageWindow is one metering window row returned by billing usage.
type UsageWindow struct {
	WindowStart time.Time         `json:"windowStart"`
	WindowEnd   time.Time         `json:"windowEnd"`
	Subject     string            `json:"subject,omitempty"`
	GroupBy     map[string]string `json:"groupBy,omitempty"`
	Value       string            `json:"value"`
}

// Usage is the usage response for one bill month.
type Usage struct {
	MeterSlug  string        `json:"meterSlug"`
	WindowSize string        `json:"windowSize"`
	Total      string        `json:"total"`
	Rows       []UsageWindow `json:"rows"`
}

// TagAllocation is one tag-cost allocation row.
type TagAllocation struct {
	TagValue string `json:"tagValue"`
	Amount   string `json:"amount"`
}

// MeteringRow is one row of a metering summary.
type MeteringRow struct {
	Key        string         `json:"key"`
	Label      string         `json:"label"`
	Tags       map[string]any `json:"tags,omitempty"`
	Compute    string         `json:"compute"`
	StorageNet string         `json:"storageNet"`
	Token      string         `json:"token"`
	Usage      string         `json:"usage"`
	Amount     string         `json:"amount"`
	Resources  int            `json:"resources,omitempty"`
}

// MeteringSummary is the metering summary response.
type MeteringSummary struct {
	BillMonth string        `json:"billMonth"`
	Mode      string        `json:"mode"`
	Range     string        `json:"range"`
	View      string        `json:"view"`
	From      string        `json:"from"`
	To        string        `json:"to"`
	Rows      []MeteringRow `json:"rows"`
	Total     string        `json:"total"`
	Tags      []string      `json:"tags"`
}

// TrendBucket is one metering trend bucket.
type TrendBucket struct {
	Bucket     time.Time `json:"bucket"`
	Label      string    `json:"label"`
	Running    int       `json:"running"`
	Hibernated int       `json:"hibernated"`
	CPU        int       `json:"cpu"`
	MemGiB     int       `json:"memGib"`
}

// QuotaSnapshot exposes tenant quota limits and current usage.
type QuotaSnapshot struct {
	MaxConcurrency    int `json:"maxConcurrency"`
	MaxTotalCPU       int `json:"maxTotalCpu"`
	MaxTotalMemGiB    int `json:"maxTotalMemGib"`
	MaxTotalStorageGB int `json:"maxTotalStorageGb"`
	MaxSingleCPU      int `json:"maxSingleCpu"`
	MaxSingleMemGiB   int `json:"maxSingleMemGib"`
	MaxSingleDiskGB   int `json:"maxSingleDiskGb"`
	MaxSingleVolGB    int `json:"maxSingleVolGb"`
	MaxRuntimeHours   int `json:"maxRuntimeHours"`
	UsedConcurrency   int `json:"usedConcurrency"`
	UsedCPU           int `json:"usedCpu"`
	UsedMemGiB        int `json:"usedMemGib"`
	UsedStorageGB     int `json:"usedStorageGb"`
}

// TenantEvent is one tenant lifecycle/audit event.
type TenantEvent struct {
	EventID    string         `json:"eventId"`
	SandboxID  string         `json:"sandboxId"`
	EventType  string         `json:"eventType"`
	Source     string         `json:"source"`
	Level      string         `json:"level"`
	Payload    map[string]any `json:"payload"`
	OccurredAt time.Time      `json:"occurredAt"`
}

// EventPage is one page of tenant events.
type EventPage struct {
	Items    []TenantEvent `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

// ExportFile is a downloaded CSV export with its server-provided filename.
type ExportFile struct {
	Filename string
	Content  []byte
}

// OverviewOptions selects the bill month for Overview.
type OverviewOptions struct {
	BillMonth string
}

// UsageOptions filters the billing usage query.
type UsageOptions struct {
	BillMonth  string
	MeterSlug  string
	WindowSize string
}

// MeteringOptions filters metering summary/export queries.
type MeteringOptions struct {
	BillMonth  string
	Mode       string
	View       string
	TagKey     string
	ResourceID string
	From       string
	To         string
}

// TrendsOptions filters metering trends.
type TrendsOptions struct {
	SiteCode   string
	TemplateID string
	Hours      int
}

// EventsOptions filters tenant event queries and exports.
type EventsOptions struct {
	Level    string
	Range    string
	Search   string
	SiteCode string
	Page     int
	PageSize int
}
