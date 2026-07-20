/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/service"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var backfillFrom, backfillTo string

// backfillCmd 补写历史月份缺少的「外币→欧元」汇率
var backfillCmd = &cobra.Command{
	Use:   "backfill",
	Short: "补写历史数据中缺少的外币→欧元汇率",
	Long: `扫描数据库中已有的「欧元→外币」记录，为缺少的「外币→欧元」方向补写反向行。

适用场景：
  早期只落了 EUR→外币，没有外币→EUR（例如 2026-07 只有欧元作 src）。

行为说明：
  - 只插入缺失行，已存在则跳过（可重复执行）
  - 反向 rate = 1 / 正向 rate；description 为「1 XXX = euro」
  - 不重新请求海关 API/页面
  - --from / --to 按自然月闭区间过滤；兼容库中 2026-7 与 2026-07

参数：
  --from   起始月 YYYY-MM（必填）
  --to     结束月 YYYY-MM（必填，含该月）
  --config 数据库等配置文件（全局参数）

示例：
  # 补 2026 年 1～7 月
  exchange-rate-gather backfill --from=2026-01 --to=2026-07 --config=config.yaml

  # 只补单月
  exchange-rate-gather backfill --from=2026-07 --to=2026-07 --config=config.yaml`,
	Run: func(cmd *cobra.Command, args []string) {
		if backfillFrom == "" || backfillTo == "" {
			fmt.Fprintln(os.Stderr, "请同时指定 --from 与 --to，格式均为 YYYY-MM，例如 --from=2026-01 --to=2026-07")
			_ = cmd.Help()
			os.Exit(1)
		}
		if err := config.InitGlobalDatabaseConnection(); err != nil {
			fmt.Fprintln(os.Stderr, "数据库连接失败:", err)
			os.Exit(1)
		}
		defer config.CloseDB()

		if err := service.BackfillInverseRates(backfillFrom, backfillTo); err != nil {
			fmt.Fprintln(os.Stderr, "回补失败:", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(backfillCmd)
	backfillCmd.Flags().StringVar(&backfillFrom, "from", "", "起始月份，格式 YYYY-MM（必填，含该月）")
	backfillCmd.Flags().StringVar(&backfillTo, "to", "", "结束月份，格式 YYYY-MM（必填，含该月）")
}
