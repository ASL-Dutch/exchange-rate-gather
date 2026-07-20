package gather

import (
	"github.com/JokerLiAnother/exchange-rate-gather/internal/model"
	"fmt"
	"strconv"
	"strings"
)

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

// DescEurToForeign 正向描述，对齐页面「1 euro = vreemde valuta」
func DescEurToForeign(currency string) string {
	return fmt.Sprintf("1 euro = %s", currency)
}

// DescForeignToEur 反向描述，对齐页面「1 vreemde valuta = euro」
func DescForeignToEur(currency string) string {
	return fmt.Sprintf("1 %s = euro", currency)
}

// EurBidirectional 按页面两列生成 EUR↔X 两条记录（换算只用乘法）。
func EurBidirectional(currency, validMonth string, eurToX, xToEur float64) []model.ExchangeRate {
	return []model.ExchangeRate{
		{
			CurrencySrc:            "EUR",
			CurrencyDst:            currency,
			CurrencyDstDescription: DescEurToForeign(currency),
			Rate:                   eurToX,
			ValidMonth:             validMonth,
		},
		{
			CurrencySrc:            currency,
			CurrencyDst:            "EUR",
			CurrencyDstDescription: DescForeignToEur(currency),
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
