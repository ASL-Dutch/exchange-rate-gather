# 钉钉告警与 API 优先降级设计

日期：2026-07-20  
分支：`feat/exchange-rate-structure-adjust`  
状态：已确认设计，待实现

## 背景

汇率采集支持 API（XML）与 Web（HTML）。API 链接曾失效，需优先走 API；失败时降级 Web 保证业务，同时通过钉钉群机器人通知开发人员排查链接变更。

钉钉自定义群机器人 Webhook **无官方 Go SDK**；采用社区成熟库处理加签与发送，本仓库薄封装便于复用。

## 目标

1. 采集默认：**API → 失败则钉钉告警 → Web 降级落库**。
2. 提供可复用包 `pkg/dingtalk`，其它 Go 模块可依赖本仓库引用。
3. 可配置：启用开关、webhook、加签 secret、消息模板。

## 非目标

- 不接入钉钉企业内部应用 / Stream OpenAPI。
- Web 失败本轮不发第二条告警（避免刷屏）。
- 不强制 `@所有人`（模板可后续扩展）。

## 依赖选型

- 使用 [`github.com/CatchZeng/dingtalk`](https://github.com/CatchZeng/dingtalk)（加签、Markdown/Text 等已实现）。
- 本仓库 `pkg/dingtalk` 对其做薄封装，对外稳定 API，屏蔽底层库细节。

## `pkg/dingtalk`（可被外部依赖）

```go
package dingtalk

type Config struct {
    WebhookURL string // 完整 webhook；空则 Send* 为 no-op
    Secret     string // 加签密钥；空则不加签
}

func New(cfg Config) *Client

func (c *Client) SendText(content string) error
func (c *Client) SendMarkdown(title, text string) error
```

- `WebhookURL` 为空或未启用：`Send*` 直接返回 nil（本地/未配置不报错）。
- 无业务、无 viper 依赖；仅封装 CatchZeng 客户端。

## 配置

```yaml
dingtalk:
  enabled: false
  webhook-url: ""
  secret: ""
  templates:
    # markdown 正文；占位符见下
    api-fallback: |
      ### 汇率采集 API 失败，已降级 Web
      - 月份: {{.Year}}-{{.Month}}
      - API: {{.APIURL}}
      - 错误: {{.Error}}
      - 时间: {{.Time}}
```

模板占位符：`Year`、`Month`、`APIURL`、`Error`、`Time`（RFC3339）。

模板渲染放在 `internal`（业务侧）；`pkg/dingtalk` 只接收最终字符串。

## 采集流程

| `exchange-rate-gather.source` | 行为 |
|-------------------------------|------|
| 空 / `api`（默认） | API → 失败则钉钉（若 enabled）→ Web；Web 成功则落库 |
| `web` | 仅 Web，不走 API、不发 API 降级告警 |

伪代码：

```
if source != "web":
  rates, err = GatherFromApi(...)
  if err != nil:
    notify.ApiFallback(...)  // 失败只打日志，不阻断降级
    rates, err = GatherFromWeb(...)
else:
  rates, err = GatherFromWeb(...)
if err != nil: return
saveRatesToDb(rates)
```

`query` 子命令：与采集相同优先级（api 优先 + 降级），**不**发钉钉（查询场景避免打扰）；或仅 log。建议 query 同样 api→web 降级但不通知。

## 本仓库接入

- `internal/config`：增加 `DingTalk` 配置段与 getter。
- `internal/notify`（或 `internal/service` 内小函数）：读配置、渲染模板、调用 `pkg/dingtalk`。
- `config.yaml` / `config-dev.yaml`：增加 `dingtalk` 示例（secret 勿提交真实值；dev 可本地填）。

## 验证

- `pkg/dingtalk`：webhook 空 → no-op；可选签名 URL 拼接单测（若封装层可测）。
- `go test ./...`、`go build ./...`。
- 手工：配置真实 webhook 后人为改坏 API URL，确认群消息 + Web 仍落库。

## 其它模块用法

```go
import "exchange-rate-gather/pkg/dingtalk"

cli := dingtalk.New(dingtalk.Config{WebhookURL: url, Secret: sec})
_ = cli.SendMarkdown("告警", "正文")
```
