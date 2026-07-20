/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/service"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile, year, month string

// rootCmd 默认命令：采集指定月份汇率并写入数据库（含 EUR↔外币双向）
var rootCmd = &cobra.Command{
	Use:   "exchange-rate-gather",
	Short: "采集荷兰海关月度汇率并写入数据库",
	Long: `从荷兰海关（Belastingdienst）获取指定月份汇率，写入 config_exchange_rate。

每次采集会写入双向记录，便于只用乘法换算：
  EUR → 外币（页面列：1 euro = vreemde valuta）
  外币 → EUR（页面列：1 vreemde valuta = euro）

数据源（exchange-rate-gather.source）：
  api（默认）优先 XML API；失败时钉钉告警（若已配置）并降级 Web
  web 仅抓页面，不走 API

子命令：
  query     在线查询（不落库；同样 api→web，不发钉钉）
  backfill  补写历史缺少的「外币→欧元」行

示例：
  exchange-rate-gather --config config.yaml
  exchange-rate-gather --config config.yaml --year 2026 --month 07`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := config.InitGlobalDatabaseConnection(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer config.CloseDB()

		service.GatherExchangeRatesAndSave(year, month)
	},
}

// Execute 由 main 调用，执行根命令。
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "config.yaml", "配置文件路径（含 MySQL、采集源等），默认使用 config.yaml")

	// year/month 仅作用于默认采集命令，不挂到子命令，避免与 backfill 的 --from/--to 混淆
	rootCmd.Flags().StringVar(&year, "year", time.Now().Format("2006"), "采集年份，格式 YYYY，默认当前年")
	rootCmd.Flags().StringVar(&month, "month", time.Now().Format("01"), "采集月份，格式 MM，默认当前月")
}

// initConfig 读取配置文件并绑定环境变量，建立到全局配置的映射
func initConfig() {
	config.BindDefaults()

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)
		viper.AddConfigPath(".")
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "ReadInConfig:", err)
	} else {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}

	if err := config.LoadAppConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "LoadAppConfig:", err)
	}
}
