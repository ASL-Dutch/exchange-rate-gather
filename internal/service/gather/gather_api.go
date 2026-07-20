package gather

import (
	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/model"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/utils"
	"log"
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
	validMonth := FormatValidMonth(xmlObj.UpdateInfo.Year, xmlObj.UpdateInfo.Month)
	var rates []model.ExchangeRate
	for _, rateXml := range xmlObj.Rates {
		eurToX, err := utils.EuropeanToFloat64(rateXml.RateForeign)
		if err != nil {
			log.Println("skip rate parse foreign:", rateXml.Currency, err)
			continue
		}
		xToEur, err := utils.EuropeanToFloat64(rateXml.RateInEuro)
		if err != nil {
			var ok bool
			xToEur, ok = InverseOf(eurToX)
			if !ok {
				log.Println("skip rate inverse:", rateXml.Currency)
				continue
			}
		}
		rates = append(rates, EurBidirectional(rateXml.Currency, validMonth, eurToX, xToEur)...)
	}
	return rates, nil
}
