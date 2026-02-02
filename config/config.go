package config

import (
	"github.com/spf13/viper"
)

// MySQLConfig 数据库连接配置（与 config.yaml mysql 一一对应）
type MySQLConfig struct {
	Driver         string `mapstructure:"driver"`
	URL            string `mapstructure:"url"`
	MaxLifeTimeMin int    `mapstructure:"max-life-time"`
	MaxOpenConns   int    `mapstructure:"max-open-connections"`
	MaxIdleConns   int    `mapstructure:"max-idle-connections"`
}

// ExchangeRateGatherApiConfig API 方式配置（与 config.yaml exchange-rate-gather.api 一一对应）
type ExchangeRateGatherApiConfig struct {
	URL string `mapstructure:"url"`
}

// ExchangeRateGatherWebConfig Web 方式配置（与 config.yaml exchange-rate-gather.web 一一对应）
type ExchangeRateGatherWebConfig struct {
	URL       string `mapstructure:"url"`
	Selectors struct {
		TableTrsSelector string `mapstructure:"table-trs-selector"`
		DstDescSelector  string `mapstructure:"dst-desc-selector"`
		DstSelector      string `mapstructure:"dst-selector"`
		RateSelector     string `mapstructure:"rate-selector"`
	} `mapstructure:"selectors"`
}

// ExchangeRateGatherConfig 汇率采集配置（与 config.yaml exchange-rate-gather 一一对应）
type ExchangeRateGatherConfig struct {
	Source string                      `mapstructure:"source"` // api | web
	Api    ExchangeRateGatherApiConfig `mapstructure:"api"`
	Web    ExchangeRateGatherWebConfig `mapstructure:"web"`
}

// AppConfig 应用全局配置（与 config.yaml 根级键一一对应）
type AppConfig struct {
	MySQL              MySQLConfig              `mapstructure:"mysql"`
	CurrencyDst        string                   `mapstructure:"currency-dst"`
	ExchangeRateGather ExchangeRateGatherConfig `mapstructure:"exchange-rate-gather"`
}

// 全局配置实例（由 Viper 加载后填充）
var App *AppConfig

// BindDefaults 设置 Viper 默认值，与 config.yaml 结构一致
func BindDefaults() {
	viper.SetDefault("mysql.driver", "mysql")
	viper.SetDefault("mysql.url", "")
	viper.SetDefault("mysql.max-life-time", 3)
	viper.SetDefault("mysql.max-open-connections", 10)
	viper.SetDefault("mysql.max-idle-connections", 10)

	viper.SetDefault("currency-dst", "CNY,USD,GBP")

	viper.SetDefault("exchange-rate-gather.source", "api")
	viper.SetDefault("exchange-rate-gather.api.url", "https://www.belastingdienst.nl/data/douane_wisselkoersen/wks.douane.wisselkoersen.dd{YEAR}{MONTH}.xml")
	viper.SetDefault("exchange-rate-gather.web.url", "https://kennisbank.douane.nl/wisselkoers-checken/?wtm={MONTH}&wty={YEAR}")
}

// LoadAppConfig 从 Viper 反序列化到 App，在 ReadInConfig 之后调用
func LoadAppConfig() error {
	App = &AppConfig{}
	return viper.Unmarshal(App)
}

// GetMySQL 返回当前 MySQL 配置（便于 sql_connector 使用）
func GetMySQL() MySQLConfig {
	if App != nil {
		return App.MySQL
	}
	return MySQLConfig{
		Driver:         viper.GetString("mysql.driver"),
		URL:            viper.GetString("mysql.url"),
		MaxLifeTimeMin: viper.GetInt("mysql.max-life-time"),
		MaxOpenConns:   viper.GetInt("mysql.max-open-connections"),
		MaxIdleConns:   viper.GetInt("mysql.max-idle-connections"),
	}
}

// GetCurrencyDst 返回需要保存的货币列表（逗号分隔）
func GetCurrencyDst() string {
	if App != nil && App.CurrencyDst != "" {
		return App.CurrencyDst
	}
	return viper.GetString("currency-dst")
}

// GetExchangeRateGatherSource 返回汇率数据来源: "api" | "web"（直接映射 App.ExchangeRateGather.Source）
func GetExchangeRateGatherSource() string {
	if App != nil && App.ExchangeRateGather.Source != "" {
		return App.ExchangeRateGather.Source
	}
	s := viper.GetString("exchange-rate-gather.source")
	if s == "" {
		return "api"
	}
	return s
}

// GetExchangeRateGatherApi 返回 API URL 模板，占位符 {YEAR} {MONTH}（直接映射 App.ExchangeRateGather.Api.URL）
func GetExchangeRateGatherApi() string {
	if App != nil && App.ExchangeRateGather.Api.URL != "" {
		return App.ExchangeRateGather.Api.URL
	}
	return viper.GetString("exchange-rate-gather.api.url")
}

// GetExchangeRateGatherURL 返回 Web URL 模板，占位符 {MONTH} {YEAR}（直接映射 App.ExchangeRateGather.Web.URL）
func GetExchangeRateGatherURL() string {
	if App != nil && App.ExchangeRateGather.Web.URL != "" {
		return App.ExchangeRateGather.Web.URL
	}
	return viper.GetString("exchange-rate-gather.web.url")
}

// GetExchangeRateGatherWebConfig 返回 Web 配置（直接映射 App.ExchangeRateGather.Web）
func GetExchangeRateGatherWebConfig() ExchangeRateGatherWebConfig {
	if App != nil && App.ExchangeRateGather.Web != (ExchangeRateGatherWebConfig{}) {
		return App.ExchangeRateGather.Web
	}
	return ExchangeRateGatherWebConfig{
		URL: viper.GetString("exchange-rate-gather.web.url"),
	}
}
