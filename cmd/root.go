/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/service"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile, year, month string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "exchange-rate-gather",
	Short: "收集汇率数据",
	Long: `建议每天执行该命令以保证每天都是最新的汇率信息。 For example:
exchange-rate-gather --config .gather.yaml
`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	Run: func(cmd *cobra.Command, args []string) {
		if err := config.InitGlobalDatabaseConnection(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer config.CloseDB()

		service.GatherExchangeRatesAndSave(year, month)
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", ".gather.yaml", "配置文件(default is $HOME/.gather.yaml)")
	rootCmd.PersistentFlags().StringVar(&year, "year", time.Now().Format("2006"), "年份,默认为当前年份")
	rootCmd.PersistentFlags().StringVar(&month, "month", time.Now().Format("01"), "月份，默认为当前月份")
	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	//rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// initConfig 读取配置文件并绑定环境变量，建立到全局配置的映射
func initConfig() {
	// 先绑定默认值，保证无配置文件时也有合理默认
	config.BindDefaults()

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)
		viper.AddConfigPath(".")
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".exchange-rate-gather")
	}

	// 环境变量覆盖：支持 MYSQL_URL、CURRENCY_DST 等（自动转小写+点号对应）
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}

	// 将 viper 反序列化到全局 App 配置，便于类型安全访问
	if err := config.LoadAppConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "LoadAppConfig:", err)
	}
}
