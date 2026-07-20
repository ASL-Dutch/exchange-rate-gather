/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/service"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var backfillFrom, backfillTo string

// backfillCmd 补写历史月份缺少的「外币→欧元」汇率（基于已有 EUR→X）
var backfillCmd = &cobra.Command{
	Use:   "backfill",
	Short: "补写缺少的外币→欧元汇率",
	Long: `扫描指定月份范围内已有的 EUR→外币记录，为缺少的外币→EUR 方向补写反向行。
换算语义与页面一致：amount_dst = amount_src × rate（只用乘法）。

示例：
  exchange-rate-gather backfill --from=2026-01 --to=2026-07 --config=.gather.yaml
  exchange-rate-gather backfill --from=2026-07 --to=2026-07`,
	Run: func(cmd *cobra.Command, args []string) {
		if backfillFrom == "" || backfillTo == "" {
			fmt.Fprintln(os.Stderr, "--from and --to are required (YYYY-MM)")
			os.Exit(1)
		}
		if err := config.InitGlobalDatabaseConnection(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer config.CloseDB()

		if err := service.BackfillInverseRates(backfillFrom, backfillTo); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(backfillCmd)
	backfillCmd.Flags().StringVar(&backfillFrom, "from", "", "起始月份 YYYY-MM（必填）")
	backfillCmd.Flags().StringVar(&backfillTo, "to", "", "结束月份 YYYY-MM（必填，含该月）")
}
