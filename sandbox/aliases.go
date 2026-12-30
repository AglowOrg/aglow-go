// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package sandbox

import cubesandbox "github.com/tencentcloud/CubeSandbox/sdk/go"

// Type aliases let callers use the branded package for both clients and all
// upstream option/result types.
type (
	APIError              = cubesandbox.APIError
	AglowError            = cubesandbox.APIError
	Action                = cubesandbox.Action
	BuildTemplateOptions  = cubesandbox.BuildTemplateOptions
	CloneOptions          = cubesandbox.CloneOptions
	CommandOptions        = cubesandbox.CommandOptions
	CommandResult         = cubesandbox.CommandResult
	Commands              = cubesandbox.Commands
	ConnectOptions        = cubesandbox.ConnectOptions
	CreateOptions         = cubesandbox.CreateOptions
	CreateSnapshotOptions = cubesandbox.CreateSnapshotOptions
	Execution             = cubesandbox.Execution
	ExecutionError        = cubesandbox.ExecutionError
	FileEntry             = cubesandbox.FileEntry
	Files                 = cubesandbox.Files
	ForkOptions           = cubesandbox.ForkOptions
	ForkResult            = cubesandbox.ForkResult
	GitHubMCPServer       = cubesandbox.GitHubMCPServer
	Inject                = cubesandbox.Inject
	ListSnapshotsOptions  = cubesandbox.ListSnapshotsOptions
	Logs                  = cubesandbox.Logs
	MCPServers            = cubesandbox.MCPServers
	Match                 = cubesandbox.Match
	NetworkOptions        = cubesandbox.NetworkOptions
	NotFoundError         = cubesandbox.NotFoundError
	OutputMessage         = cubesandbox.OutputMessage
	PauseOptions          = cubesandbox.PauseOptions
	Pty                   = cubesandbox.Pty
	PtyConnectOptions     = cubesandbox.PtyConnectOptions
	PtyCreateOptions      = cubesandbox.PtyCreateOptions
	PtyHandle             = cubesandbox.PtyHandle
	PtySize               = cubesandbox.PtySize
	Result                = cubesandbox.Result
	Rule                  = cubesandbox.Rule
	RunCodeOptions        = cubesandbox.RunCodeOptions
	Sandbox               = cubesandbox.Sandbox
	SandboxInfo           = cubesandbox.SandboxInfo
	SnapshotInfo          = cubesandbox.SnapshotInfo
	TemplateBuildJob      = cubesandbox.TemplateBuildJob
	TemplateBuildStatus   = cubesandbox.TemplateBuildStatus
	TemplateHost          = cubesandbox.TemplateHost
	TemplateInfo          = cubesandbox.TemplateInfo
	UpdateNetworkOptions  = cubesandbox.UpdateNetworkOptions
	Volume                = cubesandbox.Volume
	VolumeEntryStat       = cubesandbox.VolumeEntryStat
	VolumeFileType        = cubesandbox.VolumeFileType
	VolumeListOptions     = cubesandbox.VolumeListOptions
	VolumeMount           = cubesandbox.VolumeMount
	WatchEvent            = cubesandbox.WatchEvent
	Watcher               = cubesandbox.Watcher
	WriteEntry            = cubesandbox.WriteEntry
)

const (
	JupyterPort             = cubesandbox.JupyterPort
	DefaultMCPTemplateID    = cubesandbox.DefaultMCPTemplateID
	MCPPort                 = cubesandbox.MCPPort
	MCPTokenPath            = cubesandbox.MCPTokenPath
	MaxVolumeNameLen        = cubesandbox.MaxVolumeNameLen
	MaxVolumePrivateDataLen = cubesandbox.MaxVolumePrivateDataLen
	NeverTimeout            = cubesandbox.NeverTimeout
	VolumeFileTypeDirectory = cubesandbox.VolumeFileTypeDirectory
	VolumeFileTypeFile      = cubesandbox.VolumeFileTypeFile
	VolumeFileTypeSymlink   = cubesandbox.VolumeFileTypeSymlink
	VolumeFileTypeUnknown   = cubesandbox.VolumeFileTypeUnknown
)

var (
	ErrAuthentication     = cubesandbox.ErrAuthentication
	ErrSandboxNotFound    = cubesandbox.ErrSandboxNotFound
	ErrTemplateNotFound   = cubesandbox.ErrTemplateNotFound
	ErrVolumeNotFound     = cubesandbox.ErrVolumeNotFound
	ErrVolumeInUse        = cubesandbox.ErrVolumeInUse
	ErrVolume             = cubesandbox.ErrVolume
	ErrVolumePathNotFound = cubesandbox.ErrVolumePathNotFound
	ErrMCPGateway         = cubesandbox.ErrMCPGateway
)

var (
	DurationPtr = cubesandbox.DurationPtr
	IntPtr      = cubesandbox.IntPtr
	Uint32Ptr   = cubesandbox.Uint32Ptr
)
