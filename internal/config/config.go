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
	Source string                      `mapstructure:"source"` // api | web；空/api=优先 API 失败降级 Web；web=仅 Web
	Api    ExchangeRateGatherApiConfig `mapstructure:"api"`
	Web    ExchangeRateGatherWebConfig `mapstructure:"web"`
}

// DingTalkTemplates 钉钉消息模板（text/template）
type DingTalkTemplates struct {
	ApiFallback string `mapstructure:"api-fallback"`
}

// DingTalkConfig 钉钉群机器人配置（与 config.yaml dingtalk 一一对应）
type DingTalkConfig struct {
	Enabled    bool              `mapstructure:"enabled"`
	WebhookURL string            `mapstructure:"webhook-url"`
	Secret     string            `mapstructure:"secret"`
	Templates  DingTalkTemplates `mapstructure:"templates"`
}

// AppConfig 应用全局配置（与 config.yaml 根级键一一对应）
type AppConfig struct {
	Env                string                   `mapstructure:"env"`
	MySQL              MySQLConfig              `mapstructure:"mysql"`
	ExchangeRateGather ExchangeRateGatherConfig `mapstructure:"exchange-rate-gather"`
	DingTalk           DingTalkConfig           `mapstructure:"dingtalk"`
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

	viper.SetDefault("exchange-rate-gather.source", "api")
	viper.SetDefault("exchange-rate-gather.api.url", "https://www.belastingdienst.nl/data/douane_wisselkoersen/wks.douane.wisselkoersen.dd{YEAR}{MONTH}.xml")
	viper.SetDefault("exchange-rate-gather.web.url", "https://kennisbank.douane.nl/wisselkoers-checken/?wtm={MONTH}&wty={YEAR}")
	// 页面列：Valuta | Muntcode | Bron | 1 euro=外币 | … — rate 在第 4 列
	viper.SetDefault("exchange-rate-gather.web.selectors.table-trs-selector", ".wp-block-table > table tr")
	viper.SetDefault("exchange-rate-gather.web.selectors.dst-selector", "td:nth-child(2)")
	viper.SetDefault("exchange-rate-gather.web.selectors.rate-selector", "td:nth-child(4)")

	viper.SetDefault("env", "")
	viper.SetDefault("dingtalk.enabled", false)
	viper.SetDefault("dingtalk.webhook-url", "")
	viper.SetDefault("dingtalk.secret", "")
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

// GetEnv 返回运行环境标识（如 test / prod），供告警模板等使用
func GetEnv() string {
	if App != nil && App.Env != "" {
		return App.Env
	}
	return viper.GetString("env")
}

// GetDingTalk 返回钉钉配置（含模板）
func GetDingTalk() DingTalkConfig {
	if App != nil {
		return App.DingTalk
	}
	return DingTalkConfig{
		Enabled:    viper.GetBool("dingtalk.enabled"),
		WebhookURL: viper.GetString("dingtalk.webhook-url"),
		Secret:     viper.GetString("dingtalk.secret"),
		Templates: DingTalkTemplates{
			ApiFallback: viper.GetString("dingtalk.templates.api-fallback"),
		},
	}
}
