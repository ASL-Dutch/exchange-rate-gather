package gather

import (
	"exchange-rate-gather/internal/model"
	"fmt"
	"strconv"
	"strings"
)

const euroDstDescription = "EURO"

// FormatValidMonth 将年、月规范为 YYYY-MM（月补零）。
func FormatValidMonth(year, month string) string {
	y := strings.TrimSpace(year)
	m := strings.TrimSpace(month)
	if n, err := strconv.Atoi(m); err == nil {
		return fmt.Sprintf("%s-%02d", y, n)
	}
	if len(m) == 1 {
		m = "0" + m
	}
	return y + "-" + m
}

// EurBidirectional 按页面两列生成 EUR↔X 两条记录（换算只用乘法）。
// valutaDesc 对应页面 Valuta；反向行 description 固定为 EURO。
func EurBidirectional(currency, valutaDesc, validMonth string, eurToX, xToEur float64) []model.ExchangeRate {
	return []model.ExchangeRate{
		{
			CurrencySrc:            "EUR",
			CurrencyDst:            currency,
			CurrencyDstDescription: valutaDesc,
			Rate:                   eurToX,
			ValidMonth:             validMonth,
		},
		{
			CurrencySrc:            currency,
			CurrencyDst:            "EUR",
			CurrencyDstDescription: euroDstDescription,
			Rate:                   xToEur,
			ValidMonth:             validMonth,
		},
	}
}

// InverseOf 由正向汇率推导反向（Web 无反向列时用）。rate 为 0 时 ok=false。
func InverseOf(rate float64) (float64, bool) {
	if rate == 0 {
		return 0, false
	}
	return 1 / rate, true
}
