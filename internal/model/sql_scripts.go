package model

const (
	// QueryExchangeRateExists 查询汇率是否存在
	QueryExchangeRateExists = `select count(*) from config_exchange_rate where currency_src = ? and currency_dst = ? and valid_month = ?`

	// InsertExchangeRate 插入汇率
	InsertExchangeRate = `insert into config_exchange_rate(currency_src, currency_dst, currency_dst_description, rate, valid_month) 
values(:currency_src, :currency_dst, :currency_dst_description, :rate, :valid_month)`

	// UpdateExchangeRate 更新已存在汇率的描述与数值（用于重新采集覆盖）
	UpdateExchangeRate = `update config_exchange_rate set currency_dst_description = :currency_dst_description, rate = :rate
where currency_src = :currency_src and currency_dst = :currency_dst and valid_month = :valid_month`

	// UpdateExchangeRateDescription 仅更新描述，保留已有 rate（修复用）
	UpdateExchangeRateDescription = `update config_exchange_rate set currency_dst_description = :currency_dst_description
where currency_src = :currency_src and currency_dst = :currency_dst and valid_month = :valid_month`

	// QueryDistinctValidMonths 全部已出现的 valid_month 标签（用于与源站月份对齐写法）
	QueryDistinctValidMonths = `select distinct valid_month from config_exchange_rate`

	// QueryEurAsSrcRates 查询欧元作为源货币的汇率（回补只用这些列；避免 NULL 时间字段扫进 string）
	QueryEurAsSrcRates = `select currency_src, currency_dst, currency_dst_description, rate, valid_month
from config_exchange_rate where currency_src = 'EUR'`
)
