/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/service"

	"github.com/spf13/cobra"
)

var backfillFrom, backfillTo, backfillMode string

// backfillCmd 按模式回补/修复历史汇率
var backfillCmd = &cobra.Command{
	Use:   "backfill",
	Short: "按月份范围回补或修复汇率数据",
	Long: `按 --mode 对指定月份范围做回补/修复。

模式：
  inverse（默认）
    扫描库内已有「欧元→外币」，为缺少的「外币→欧元」补写反向行。
    不重新请求海关 API/页面；反向 rate = 1 / 正向 rate。

  all
    对范围内每月从源站拉取全量货币对（API 优先，失败降级 Web）。
    - 库中没有的货币对：插入（含双向）
    - 已存在：保留当前 rate，仅修正 description
    用于库内某月只有少量国家、需要补齐其它货币的场景。

参数：
  --from   起始月 YYYY-MM（必填）
  --to     结束月 YYYY-MM（必填，含该月）
  --mode   inverse | all（默认 inverse）
  --config 数据库等配置文件（全局参数）

示例：
  # 仅补写缺少的反向行
  exchange-rate-gather backfill --from=2026-01 --to=2026-07 --config=config.yaml

  # 从源站补齐范围内全部货币（已有 rate 不覆盖）
  exchange-rate-gather backfill --mode=all --from=2026-07 --to=2026-07 --config=config.yaml`,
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

		if err := service.Backfill(backfillFrom, backfillTo, backfillMode); err != nil {
			fmt.Fprintln(os.Stderr, "回补失败:", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(backfillCmd)
	backfillCmd.Flags().StringVar(&backfillFrom, "from", "", "起始月份，格式 YYYY-MM（必填，含该月）")
	backfillCmd.Flags().StringVar(&backfillTo, "to", "", "结束月份，格式 YYYY-MM（必填，含该月）")
	backfillCmd.Flags().StringVar(&backfillMode, "mode", service.BackfillModeInverse, "修复模式：inverse（仅补反向）| all（源站全量补齐，保留已有 rate）")
}
