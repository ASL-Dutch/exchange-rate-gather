package gather

import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/model"
	"exchange-rate-gather/internal/utils"
	"fmt"
	"strings"
)

// GatherFromApi 通过 XML API 获取指定年月的汇率（与 config exchange-rate-gather.api 对应）
func GatherFromApi(year, month string) ([]model.ExchangeRate, error) {
	tpl := config.GetExchangeRateGatherApi()
	apiURL := strings.ReplaceAll(tpl, "{YEAR}", year)
	apiURL = strings.ReplaceAll(apiURL, "{MONTH}", month)
	body, err := utils.HttpGet(apiURL)
	if err != nil {
		return nil, err
	}
	return parseExchangeRateFromXmlBody(body)
}

func parseExchangeRateFromXmlBody(body string) ([]model.ExchangeRate, error) {
	var xmlObj model.ExchangeRateXml
	if err := utils.XmlToStruct(body, &xmlObj, "ISO-8859-1"); err != nil {
		return nil, err
	}
	var rates []model.ExchangeRate
	for _, rateXml := range xmlObj.Rates {
		rate, _ := utils.EuropeanToFloat64(rateXml.Rate)
		rates = append(rates, model.ExchangeRate{
			CurrencySrc:            "EUR",
			CurrencyDst:            rateXml.Currency,
			CurrencyDstDescription: rateXml.Description,
			Rate:                   rate,
			ValidMonth:             fmt.Sprintf("%s-%s", xmlObj.UpdateInfo.Year, xmlObj.UpdateInfo.Month),
		})
	}
	return rates, nil
}
