# aglow — Go SDK

`github.com/agloworg/aglow-go` 是扶光（Aglow）沙箱的官方 Go SDK（兼容 E2B 接口），
提供 `aglow` 根包与 `core` / `sandbox` / `billing` 领域子包，以及 `AGLOW_*` 环境
变量（兼容回退 `E2B_*`）。

Module：`github.com/agloworg/aglow-go`

## 安装 / 使用

```bash
go get github.com/agloworg/aglow-go@v0.6.5
```

```go
import aglow "github.com/agloworg/aglow-go"

client := aglow.NewClientFromEnv() // 读取 AGLOW_* / E2B_*
defer client.Close()

health, err := client.Health(ctx)
templates, err := client.ListTemplates(ctx)
sb, err := client.Create(ctx, aglow.CreateOptions{})
if err != nil {
    log.Fatal(err)
}
result, err := sb.RunCode(ctx, "1 + 1", aglow.RunCodeOptions{})
fmt.Println(result.Text)
_ = sb.Kill(ctx)

// 或显式配置：
client = aglow.NewClient(aglow.Config{
    APIURL:     "https://api.example.com",
    TemplateID: "tpl-xxx",
})
```

`Client` 提供兼容 E2B 接口的 `Create` / `Connect` / `List` / `ListV2` / `Health` /
snapshot / Template / Volume 等方法；`aliases.go` 导出了全部选项、结果、错误和常量
类型别名（如 `CreateOptions`、`Sandbox`、`SnapshotInfo`、`TemplateInfo`、
`VolumeInfo`、`APIError`、`AglowError`）。

领域子包也可直接导入：`github.com/agloworg/aglow-go/sandbox` 提供沙箱客户端与全部类型别名，
`github.com/agloworg/aglow-go/core` 提供共享配置，`github.com/agloworg/aglow-go/billing` 提供账单/用量查询；
根包 `github.com/agloworg/aglow-go` 作为兼容门面复用它们。

## 账单与用量（`github.com/agloworg/aglow-go/billing`）

```go
import (
    "context"

    "github.com/agloworg/aglow-go/billing"
)

client := billing.NewClientFromEnv()
overview, err := client.Overview(ctx, billing.OverviewOptions{BillMonth: "2026-12"})
summary, err := client.MeteringSummary(ctx, billing.MeteringOptions{BillMonth: "2026-12", View: "sku"})
csv, err := client.MeteringExport(ctx, billing.MeteringOptions{BillMonth: "2026-12"})
_ = overview
_ = summary
_ = csv
```

`Client` 提供 `Overview`、`Settlements`、`Usage`、`Tags`、`MeteringSummary`、
`MeteringTrends`、`MeteringExport`、`ResourceSlices`、`Quotas`、`Events`、
`EventsExport`；金额字段保持十进制字符串；导出返回 `ExportFile{Filename, Content}`。
账单/配额/事件接口需要具备控制面权限的 API Key。完整参数见
`skills/aglow/references/billing.md`。

## 创建规格与运行中扩容

创建时通过 `CreateOptions` 传入规格（单位：CPU 毫核，内存 MiB，rootfs Kubernetes quantity）：

```go
cpu, memory := uint32(4000), uint32(2048)
sb, err := client.Create(ctx, aglow.CreateOptions{
    CPU:        &cpu,      // 毫核，4000 = 4 vCPU
    Memory:     &memory,   // MiB
    RootfsSize: "20Gi",    // Kubernetes quantity
})
```

运行中缩放通过 `Client.ResizeSandbox(ctx, sandboxID, opts)`（也可在
`github.com/agloworg/aglow-go/sandbox` 客户端上调用）。它直接请求 Aglow 网关 API
`POST /sandboxes/{id}/resize`：

```go
resp, err := client.ResizeSandbox(ctx, sb.SandboxID, aglow.ResizeOptions{
    CPU:        aglow.Uint32Ptr(4000), // 毫核
    Memory:     aglow.Uint32Ptr(2048), // MiB
    DiskSizeMB: aglow.Uint32Ptr(4096), // MiB
    // RootfsSize: "4Gi",              // Kubernetes quantity；与 DiskSizeMB 同时给出时要求一致
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(resp.CPUMilli, resp.MemoryMB, resp.DiskSizeMB)
if resp.Resources != nil && resp.Resources.Disk != nil {
    fmt.Println(resp.Resources.Disk.Status)  // applied / skipped / failed / unknown
    fmt.Println(resp.Resources.Disk.Current) // 字节
}
```

- 根包与 `github.com/agloworg/aglow-go/sandbox` 均导出 `ResizeOptions`、`ResizeResponse`、
  `ResizeResources`、`ResizeResource`。
- 请求字段：`CPU`（毫核，必须为 1000 的倍数即整 vCPU）、`Memory`（MiB，增量须按
  128 MiB 对齐）、`DiskSizeMB`（MiB，512 MiB 步进）、`RootfsSize`（Kubernetes
  quantity，512 MiB 步进）；省略的维度保持不变；仅运行态、仅向上扩容（CPU/内存不可
  缩容），目标超出模板上限返回 409。
- 错误：400/409/501 等返回 `*aglow.APIError`（`StatusCode` 为 HTTP 状态码），
  404 同时匹配 `errors.Is(err, aglow.ErrSandboxNotFound)`，消息包含
  `resize sandbox ... failed` 及服务端详情；无目标或非法目标在发请求前返回错误。
- `WithHTTPClient` 注入的 HTTP client 同时用于沙箱调用与 `ResizeSandbox`，`Close()`
  会释放其空闲连接。

## 配置

`APIURL` 是 aglow API 网关地址（例如 `https://api.<domain>`，本地默认
`http://127.0.0.1:8080`）；SDK 只连接网关，不直连底层运行时服务。

| aglow | 兼容回退 |
|---|---|
| `AGLOW_API_URL` | `E2B_API_URL`（网关地址） |
| `AGLOW_API_KEY` | `E2B_API_KEY` |
| `AGLOW_TEMPLATE_ID` | — |
| `AGLOW_MCP_TEMPLATE_ID` | — |
| `AGLOW_PROXY_NODE_IP` | — |
| `AGLOW_PROXY_PORT_HTTP` | — |
| `AGLOW_PROXY_SCHEME` | — |
| `AGLOW_SANDBOX_DOMAIN` | — |
| `AGLOW_TIMEOUT` | — |
| `AGLOW_REQUEST_TIMEOUT` | — |

## 测试

```bash
cd go
go vet ./...
go test ./...
```

测试使用本地 `httptest` 假服务验证环境变量优先级、鉴权头以及 health / template /
sandbox / volume / resize 调用，不依赖真实部署。
