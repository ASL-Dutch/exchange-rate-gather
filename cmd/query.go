/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/JokerLiAnother/exchange-rate-gather/internal/service"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var (
	queryCurrency string
	queryYear     string
	queryMonth    string
)

// queryCmd 在线查询指定月份汇率（不写库），便于核对采集源数据
var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "在线查询指定月份的欧元↔外币汇率（不落库）",
	Long: `从配置的采集源（api/web）拉取指定月份汇率并打印，不写入数据库。

输出含双向记录（与落库语义一致）：
  EUR → 外币、外币 → EUR；换算：amount_dst = amount_src × rate

参数：
  --year / --month   查询年月，默认当前月
  --currency         只显示与该外币相关的双向行；省略则打印全部

示例：
  exchange-rate-gather query --currency=USD
  exchange-rate-gather query --year=2026 --month=07 --currency=USD
  exchange-rate-gather query --year=2026 --month=07`,
	Run: func(cmd *cobra.Command, args []string) {
		rates, err := service.GetRates(queryYear, queryMonth)
		if err != nil {
			fmt.Fprintln(os.Stderr, "查询失败:", err)
			os.Exit(1)
		}
		log.Println("Src\tDst\tDescription\tRate\tValidMonth")
		for _, rate := range rates {
			if queryCurrency != "" && rate.CurrencyDst != queryCurrency && rate.CurrencySrc != queryCurrency {
				continue
			}
			log.Printf("%s\t%s\t%s\t%f\t%s\n", rate.CurrencySrc, rate.CurrencyDst, rate.CurrencyDstDescription, rate.Rate, rate.ValidMonth)
		}
	},
}

func init() {
	rootCmd.AddCommand(queryCmd)

	now := time.Now()
	queryCmd.Flags().StringVar(&queryCurrency, "currency", "", "外币代码，如 USD；只显示 EUR↔该币；省略则显示全部")
	queryCmd.Flags().StringVar(&queryYear, "year", now.Format("2006"), "查询年份 YYYY，默认当前年")
	queryCmd.Flags().StringVar(&queryMonth, "month", now.Format("01"), "查询月份 MM，默认当前月")
}
