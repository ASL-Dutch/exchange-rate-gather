# EUR↔外币双向汇率设计

日期：2026-07-20  
分支：`feat/exchange-rate-structure-adjust`  
状态：已确认，待实现

## 目标

支持「欧元 ↔ 其他货币」双向换算（如 EUR→USD、USD→EUR），换算只用乘法：`amount_dst = amount_src × rate`。  
不改 `config_exchange_rate` 表结构；尽量不影响只查 `EUR→*` 的现有调用方。

页面对照（荷兰海关 Wisselkoersen）：

| 页面列 | 落库 |
|--------|------|
| Valuta（如 AUSTRALIE - DOLLAR） | `currency_dst_description`（正向行） |
| 1 euro = vreemde valuta | `EUR → X`，rate = 该列 / XML `tariefInVreemdeValuta` |
| 1 vreemde valuta = euro | `X → EUR`，rate = 该列 / XML `tariefInEuro`；`currency_dst_description` = `EURO` |

## 非目标

- 不物化 USD→CNY 等非 EUR 交叉汇率
- 不改 schema（含精度）；`decimal(10,6)` 对部分 `tariefInEuro` 可能截断，接受为现状
- 不覆盖已有反向行

## 采集双写

每次解析到一条外币汇率时写入两行：

1. `src=EUR, dst=X, description=muntSoort/Valuta, rate=正向`
2. `src=X, dst=EUR, description=EURO, rate=反向`

- **API**：正向 `tariefInVreemdeValuta`，反向 `tariefInEuro`
- **Web**：正向沿用现有列；反向无独立 selector 时用 `1/正向`（rate≠0）；有 selector 配置时可后续扩展
- **`currency-dst` 过滤**：按「非 EUR 一侧」货币过滤，使配置 `USD` 时同时写入 EUR→USD 与 USD→EUR
- **去重**：仍用 `(currency_src, currency_dst, valid_month)`；已存在则跳过

`valid_month`：新写入尽量规范为 `YYYY-MM`（月补零）；与库中历史 `YYYY-M` 并存时回补按解析匹配。

## 回补命令 `backfill`

用 `cobra-cli add backfill` 生成，风格与 `query` 一致。

```bash
exchange-rate-gather backfill --from=2026-01 --to=2026-07 --config=.gather.yaml
```

| Flag | 含义 |
|------|------|
| `--from` | 起始月 `YYYY-MM`（必填） |
| `--to` | 结束月 `YYYY-MM`（必填，含） |
| `--config` | 沿用 root |

逻辑：

1. 查出范围内所有 `currency_src='EUR'` 行（在 Go 侧解析 `valid_month`，兼容 `2026-7` / `2026-07`）
2. 若不存在同月 `X→EUR`，则插入 `rate=1/原rate`，`description=EURO`
3. 已存在跳过；原 rate=0 跳过并打日志
4. 不重打 API；幂等

## 验证

- 解析 `tmp/case/wisselkoersen202607.xml`：USD 应产出两条，反向接近页面 `1 vreemde valuta = euro`
- `go build ./...`
- backfill 对已有反向行二次执行不重复插入
