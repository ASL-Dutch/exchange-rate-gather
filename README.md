# exchange-rate-gather

从荷兰海关（Belastingdienst / Douane）采集月度汇率，写入 MySQL，并支持 EUR↔外币双向换算（换算只需乘法：`amount_dst = amount_src × rate`）。

数据源优先 XML API；失败时可自动降级为网页抓取，并通过钉钉群机器人通知开发人员。

## 功能概览

| 能力 | 说明 |
|------|------|
| 采集落库 | 默认命令拉取指定年月汇率，写入 `config_exchange_rate` |
| 双向汇率 | 同时写入 `EUR→外币` 与 `外币→EUR`，描述分别为 `1 euro = USD` / `1 USD = euro` |
| API 优先 | `source: api` 时先请求 XML；失败则钉钉告警并降级 Web |
| query | 在线查询当月（或指定月）汇率，不写库 |
| backfill | 按月份范围回补/修复：`inverse` 补反向行，或 `all` 从源站补齐全量货币 |
| `pkg/dingtalk` | 可被其它 Go 模块依赖的钉钉机器人封装 |

## 要求

- Go 1.19+
- MySQL 5.7+ / 8.x
- 生产部署建议 Linux amd64

## 安装与本地运行

```bash
git clone git@github.com:JokerLiAnother/exchange-rate-gather.git
cd exchange-rate-gather
go mod tidy

# 复制并修改配置
cp config.yaml /path/to/config.yaml
# 编辑 mysql.url、dingtalk 等

go run . --config /path/to/config.yaml
```

或使用已发布的二进制（见 [Releases](https://github.com/JokerLiAnother/exchange-rate-gather/releases)）。

## 数据表

建议 `rate` 使用 `DECIMAL(16,8)`，避免 EUR→VND / IDR 等大汇率写入失败。

```sql
CREATE TABLE IF NOT EXISTS config_exchange_rate
(
    id                       BIGINT AUTO_INCREMENT PRIMARY KEY,
    currency_src             VARCHAR(10)    NOT NULL COMMENT '源货币',
    currency_dst             VARCHAR(10)    NOT NULL COMMENT '目标货币',
    currency_dst_description VARCHAR(40)    NOT NULL DEFAULT '' COMMENT '如 1 euro = USD',
    rate                     DECIMAL(16, 8) NOT NULL DEFAULT 0 COMMENT '1 src = rate dst',
    valid_month              VARCHAR(10)    NOT NULL COMMENT '有效月份，如 2024-01',
    gmt_create               DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    gmt_modified             DATETIME NULL ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_currency_src_dst_month_idx (currency_src, currency_dst, valid_month)
) ENGINE = InnoDB
  DEFAULT CHARSET = utf8mb4
  COMMENT = '荷兰海关月度汇率；换算：amount_dst = amount_src × rate';
```

若表已是 `DECIMAL(10,6)`，可执行：

```sql
ALTER TABLE config_exchange_rate MODIFY rate DECIMAL(16, 8) NOT NULL DEFAULT 0;
```

## 配置文件

默认读取 `config.yaml`，可用 `--config` 指定路径。

```yaml
env: prod   # 可选，告警模板可用 {{.Env}}

mysql:
  driver: mysql
  url: "USER:PASSWORD@tcp(HOST:PORT)/DATABASE"
  max-life-time: 3
  max-open-connections: 10
  max-idle-connections: 10

exchange-rate-gather:
  # api（默认）= 优先 XML，失败告警后降级 Web；web = 仅抓页面
  source: api
  api:
    url: "https://kennisbank.douane.nl/wp-content/uploads/wisselkoersen/{YEAR}{MONTH}.xml"
  web:
    url: "https://kennisbank.douane.nl/wisselkoers-checken/?wtm={MONTH}&wty={YEAR}"
    selectors:
      table-trs-selector: ".wp-block-table > table tr"
      dst-desc-selector: "td:nth-child(1)"
      dst-selector: "td:nth-child(2)"      # Muntcode
      rate-selector: "td:nth-child(4)"     # 1 euro = 外币（第 3 列是 Bron，勿用）

dingtalk:
  enabled: false
  webhook-url: ""   # 完整 webhook 或仅 access_token
  secret: ""        # 开启加签时填写 SEC...
  templates:
    api-fallback: |
      ### 汇率采集(exchange-rate-gather) `{{.Env}}` API 失败，已降级 Web
      - 月份: {{.Year}}-{{.Month}}
      - API: {{.APIURL}}
      - 错误: {{.Error}}
      - 时间: {{.Time}}
```

模板占位符：`Env`、`Year`、`Month`、`APIURL`、`Error`、`Time`。

## 命令

### 采集并落库（默认命令）

```bash
# 当前年月
exchange-rate-gather --config config.yaml

# 指定年月
exchange-rate-gather --config config.yaml --year 2024 --month 07
```

| 参数 | 说明 |
|------|------|
| `--config` | 配置文件路径，默认 `config.yaml` |
| `--year` | 年份 YYYY，默认当前年 |
| `--month` | 月份 MM，默认当前月 |

已存在的 `(currency_src, currency_dst, valid_month)` 会更新 `rate` 与 `currency_dst_description`。

### query（在线查询，不落库）

```bash
exchange-rate-gather query --currency=USD
exchange-rate-gather query --year=2024 --month=07 --currency=USD
exchange-rate-gather query --year=2024 --month=07   # 全部货币
```

同样优先 API、失败降级 Web，但**不发送**钉钉。

### backfill（回补 / 修复）

```bash
# 默认：仅按库内 EUR→X 补写缺少的 X→EUR（不请求源站）
exchange-rate-gather backfill --from=2024-01 --to=2024-12 --config config.yaml

# 从源站拉取范围内每月全量货币：缺失插入；已存在保留 rate，只修 description
exchange-rate-gather backfill --mode=all --from=2024-07 --to=2024-07 --config config.yaml
```

| 参数 | 说明 |
|------|------|
| `--from` | 起始月 `YYYY-MM`（必填，含） |
| `--to` | 结束月 `YYYY-MM`（必填，含） |
| `--mode` | `inverse`（默认）：只补反向行；`all`：源站全量补齐，**不覆盖**已有 rate |

某月库里只有少量国家时，用 `--mode=all` 才会从海关拉全量并插入缺失货币对。

## 引用 `pkg/dingtalk`

其它 Go 项目可直接依赖本仓库的钉钉封装：

```bash
go get github.com/JokerLiAnother/exchange-rate-gather@latest
```

```go
package main

import (
	"log"

	"github.com/JokerLiAnother/exchange-rate-gather/pkg/dingtalk"
)

func main() {
	cli := dingtalk.New(dingtalk.Config{
		WebhookURL: "https://oapi.dingtalk.com/robot/send?access_token=...",
		Secret:     "SECxxx", // 未开加签可留空
	})
	if err := cli.SendMarkdown("告警标题", "### 正文\n- item"); err != nil {
		log.Fatal(err)
	}
	_ = cli.SendText("纯文本消息")
}
```

- `WebhookURL` 为空时，`Send*` 为 no-op（不报错），便于本地关闭告警。
- 底层使用 [CatchZeng/dingtalk](https://github.com/CatchZeng/dingtalk) 处理加签与发送。

## 编译与打包

仅产出 Linux amd64：

```bash
make build     # dist/exchange-rate-gather
make package   # dist/exchange-rate-gather-<version>-linux-amd64.tar.gz
               # 内含：二进制、config.yaml、README.md
make clean
```

推送符合 `v*` 的 tag 后，GitHub Actions 会自动构建上述包并创建 Release。

```bash
git tag v1.0.0
git push origin v1.0.0
```

## 部署建议（crontab）

荷兰海关通常在**每月最后一天**发布下月汇率。建议在每月 1 日凌晨采集当月数据（或月末采集下月，按运维习惯二选一）。

1. 解压发布包到固定目录，例如 `/opt/exchange-rate-gather/`
2. 编辑同目录下 `config.yaml`（填写真实 MySQL、钉钉等）
3. 确认二进制可执行：`chmod +x exchange-rate-gather`
4. 配置 crontab（以部署用户执行 `crontab -e`）：

```cron
# 每月 1 日 00:10 采集当月汇率（使用包内配置）
10 0 1 * * cd /opt/exchange-rate-gather && ./exchange-rate-gather --config ./config.yaml >> /var/log/exchange-rate-gather.log 2>&1
```

可选：月末预拉下月（需自行计算下月；也可用两次任务只采「当前月」更简单）。

日志目录需可写；可用 `logrotate` 管理 `/var/log/exchange-rate-gather.log`。

健康检查示例：

```bash
# 手动跑当月
./exchange-rate-gather --config ./config.yaml

# 仅查询不写库
./exchange-rate-gather query --currency=USD --config ./config.yaml
```

## 许可证

见仓库根目录 `LICENSE`。
