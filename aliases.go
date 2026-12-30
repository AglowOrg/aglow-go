// Copyright (c) 2026 aglow contributors.
// SPDX-License-Identifier: Apache-2.0

package aglow

import "github.com/agloworg/aglow-go/sandbox"

// Type aliases let callers use the root compatibility facade for both clients
// and all upstream option/result types. They reuse the sandbox domain package
// so the two entry points cannot drift apart.
type (
	APIError                           = sandbox.APIError
	AglowError                         = sandbox.AglowError
	Action                             = sandbox.Action
	BuildTemplateOptions               = sandbox.BuildTemplateOptions
	CloneOptions                       = sandbox.CloneOptions
	CommandOptions                     = sandbox.CommandOptions
	CommandResult                      = sandbox.CommandResult
	Commands                           = sandbox.Commands
	ConnectOptions                     = sandbox.ConnectOptions
	CreateOptions                      = sandbox.CreateOptions
	CreateSnapshotOptions              = sandbox.CreateSnapshotOptions
	CreateVolumeOptions                = sandbox.CreateVolumeOptions
	CreateVolumeWithPrivateDataOptions = sandbox.CreateVolumeWithPrivateDataOptions
	Execution                          = sandbox.Execution
	ExecutionError                     = sandbox.ExecutionError
	FileEntry                          = sandbox.FileEntry
	Files                              = sandbox.Files
	ForkOptions                        = sandbox.ForkOptions
	ForkResult                         = sandbox.ForkResult
	GitHubMCPServer                    = sandbox.GitHubMCPServer
	Inject                             = sandbox.Inject
	ListSnapshotsOptions               = sandbox.ListSnapshotsOptions
	Logs                               = sandbox.Logs
	MCPServers                         = sandbox.MCPServers
	Match                              = sandbox.Match
	NetworkOptions                     = sandbox.NetworkOptions
	NotFoundError                      = sandbox.NotFoundError
	OutputMessage                      = sandbox.OutputMessage
	PauseOptions                       = sandbox.PauseOptions
	Pty                                = sandbox.Pty
	PtyConnectOptions                  = sandbox.PtyConnectOptions
	PtyCreateOptions                   = sandbox.PtyCreateOptions
	PtyHandle                          = sandbox.PtyHandle
	PtySize                            = sandbox.PtySize
	ResizeOptions                      = sandbox.ResizeOptions
	ResizeResource                     = sandbox.ResizeResource
	ResizeResources                    = sandbox.ResizeResources
	ResizeResponse                     = sandbox.ResizeResponse
	Result                             = sandbox.Result
	Rule                               = sandbox.Rule
	RunCodeOptions                     = sandbox.RunCodeOptions
	Sandbox                            = sandbox.Sandbox
	SandboxInfo                        = sandbox.SandboxInfo
	SnapshotInfo                       = sandbox.SnapshotInfo
	TemplateBuildJob                   = sandbox.TemplateBuildJob
	TemplateBuildStatus                = sandbox.TemplateBuildStatus
	TemplateHost                       = sandbox.TemplateHost
	TemplateInfo                       = sandbox.TemplateInfo
	UpdateNetworkOptions               = sandbox.UpdateNetworkOptions
	Volume                             = sandbox.Volume
	VolumeEntryStat                    = sandbox.VolumeEntryStat
	VolumeFileType                     = sandbox.VolumeFileType
	VolumeInfo                         = sandbox.VolumeInfo
	VolumeListOptions                  = sandbox.VolumeListOptions
	VolumeMount                        = sandbox.VolumeMount
	VolumeUsage                        = sandbox.VolumeUsage
	WatchEvent                         = sandbox.WatchEvent
	Watcher                            = sandbox.Watcher
	WriteEntry                         = sandbox.WriteEntry
)

const (
	JupyterPort             = sandbox.JupyterPort
	DefaultMCPTemplateID    = sandbox.DefaultMCPTemplateID
	MCPPort                 = sandbox.MCPPort
	MCPTokenPath            = sandbox.MCPTokenPath
	MaxVolumeNameLen        = sandbox.MaxVolumeNameLen
	MaxVolumePrivateDataLen = sandbox.MaxVolumePrivateDataLen
	NeverTimeout            = sandbox.NeverTimeout
	VolumeFileTypeDirectory = sandbox.VolumeFileTypeDirectory
	VolumeFileTypeFile      = sandbox.VolumeFileTypeFile
	VolumeFileTypeSymlink   = sandbox.VolumeFileTypeSymlink
	VolumeFileTypeUnknown   = sandbox.VolumeFileTypeUnknown
)

var (
	ErrAuthentication     = sandbox.ErrAuthentication
	ErrSandboxNotFound    = sandbox.ErrSandboxNotFound
	ErrTemplateNotFound   = sandbox.ErrTemplateNotFound
	ErrVolumeNotFound     = sandbox.ErrVolumeNotFound
	ErrVolumeInUse        = sandbox.ErrVolumeInUse
	ErrVolume             = sandbox.ErrVolume
	ErrVolumePathNotFound = sandbox.ErrVolumePathNotFound
	ErrMCPGateway         = sandbox.ErrMCPGateway
)

var (
	DurationPtr = sandbox.DurationPtr
	IntPtr      = sandbox.IntPtr
	Uint32Ptr   = sandbox.Uint32Ptr
)
