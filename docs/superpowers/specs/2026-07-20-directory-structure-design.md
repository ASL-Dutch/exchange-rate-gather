# 工程目录结构调整设计

日期：2026-07-20  
分支：`feat/exchange-rate-structure-adjust`  
状态：已确认设计，待实现

## 背景

当前包平铺在仓库根目录（`config` / `model` / `service` / `utils`），不符合 Go 常见布局，也不利于后续汇率信息结构演进。本地样例与日志缺少统一落点。

本轮只做目录与 import 路径调整，不改业务语义。

## 目标

1. 将内部实现包迁入 `internal/`，保持 `main.go` 与 `cmd/` 在根目录。
2. 增加 `tmp/`，用于本地日志、case 等临时文件；内容不入库，仅保留目录占位。

## 非目标

- 不调整汇率字段、表结构、采集逻辑。
- 不把 `cmd` 迁入 `internal`。
- 不提交 `wisselkoersen202607.xml` 或其他 case/日志文件。
- 不改为 `cmd/exchange-rate-gather/main.go` 标准多命令布局。

## 目标结构

```
exchange-rate-gather/
├── main.go
├── cmd/
├── internal/
│   ├── config/
│   ├── model/
│   ├── service/
│   │   └── gather/
│   └── utils/
├── tmp/
│   └── .gitkeep
├── config.yaml
├── config-dev.yaml
├── go.mod
├── Makefile
├── README.md
└── docs/superpowers/specs/
```

## 迁移方案

采用 **`git mv` + 批量更新 import**（一次性完成）：

| 原路径 | 新路径 |
|--------|--------|
| `config/` | `internal/config/` |
| `model/` | `internal/model/` |
| `service/` | `internal/service/` |
| `utils/` | `internal/utils/` |

Import 统一替换：

- `exchange-rate-gather/config` → `exchange-rate-gather/internal/config`
- `exchange-rate-gather/model` → `exchange-rate-gather/internal/model`
- `exchange-rate-gather/service` → `exchange-rate-gather/internal/service`
- `exchange-rate-gather/service/gather` → `exchange-rate-gather/internal/service/gather`
- `exchange-rate-gather/utils` → `exchange-rate-gather/internal/utils`

`main.go` 对 `exchange-rate-gather/cmd` 的引用保持不变。

## `tmp/` 约定

- 创建 `tmp/.gitkeep`，保证空目录可提交。
- `.gitignore`：忽略 `tmp/*`，例外保留 `!tmp/.gitkeep`（替换现有 `/tmp/` 规则）。
- 运行期日志、XML case 等由开发者自行放入 `tmp/`，不进版本库。
- 根目录已有未跟踪样例 `wisselkoersen202607.xml`：本轮不提交；需要时手动移入 `tmp/`。

## 验证

- `go build ./...` 通过。
- 必要时跑既有 CLI 冒烟（gather / query），确认无路径回归。

## 后续（本 spec 范围外）

汇率信息结构本身的字段/表结构调整，在本目录迁移合并后再单开设计与实现。
