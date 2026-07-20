package service

import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/model"
	"exchange-rate-gather/internal/service/gather"
	"log"
	"strings"
	"time"
)

// saveRatesToDb 将汇率列表按 currency-dst 过滤后写入数据库（共用逻辑）
func saveRatesToDb(rates []model.ExchangeRate) {
	dsts := config.GetCurrencyDst()
	for _, rate := range rates {
		if dsts != "" && !strings.Contains(dsts, rate.CurrencyDst) {
			continue
		}
		log.Println("Save exchange rate: ", rate)
		var count int
		err := config.DB.Get(&count, model.QueryExchangeRateExists, rate.CurrencySrc, rate.CurrencyDst, rate.ValidMonth)
		if err != nil {
			log.Println("Query exchange rate error: ", err)
			continue
		}
		if count > 0 {
			log.Println("Exchange rate already exists: ", rate)
		} else {
			_, err = config.DB.NamedExec(model.InsertExchangeRate, rate)
			if err != nil {
				log.Println("Save exchange rate error: ", err)
			}
		}
	}
}

// GatherExchangeRatesAndSave 统一入口：根据配置 exchange-rate-gather.source 选择 api 或 web 获取汇率并落库
func GatherExchangeRatesAndSave(year, month string) {
	source := strings.ToLower(strings.TrimSpace(config.GetExchangeRateGatherSource()))
	var rates []model.ExchangeRate
	var err error
	if source == "web" {
		log.Println("Gather source: web")
		rates, err = gather.GatherFromWeb(year, month)
	} else {
		log.Println("Gather source: api")
		rates, err = gather.GatherFromApi(year, month)
	}
	if err != nil {
		log.Println("Gather exchange rates error: ", err)
		return
	}
	saveRatesToDb(rates)
}

// GatherExchangeRatesAndSaveCurrent 使用当前年月采集并落库
func GatherExchangeRatesAndSaveCurrent() {
	now := time.Now()
	GatherExchangeRatesAndSave(now.Format("2006"), now.Format("01"))
}

// GetRates 命令行查询汇率
func GetRates(year, month string) ([]model.ExchangeRate, error) {
	source := strings.ToLower(strings.TrimSpace(config.GetExchangeRateGatherSource()))
	if source == "api" {
		return gather.GatherFromApi(year, month)
	} else {
		return gather.GatherFromWeb(year, month)
	}
}
