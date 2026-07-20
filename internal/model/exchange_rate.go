package model

import "encoding/xml"

// ExchangeRate 汇率
// rate 语义对齐荷兰海关页面：amount_dst = amount_src × rate（只用乘法）
type (
	ExchangeRate struct {
		// ID 主键
		ID int64 `db:"id" json:"id"`
		// CurrencySrc 源货币
		CurrencySrc string `db:"currency_src" json:"currencySrc"`

		// CurrencyDst 目标货币
		CurrencyDst string `db:"currency_dst" json:"currencyDst"`

		// CurrencyDstDescription 换算方向说明，如 "1 euro = USD" / "1 USD = euro"
		CurrencyDstDescription string `db:"currency_dst_description" json:"currencyDstDescription"`

		// Rate 汇率：1 单位 src = rate 单位 dst
		Rate float64 `db:"rate" json:"rate"`
		// ValidMonth 有效月份，格式 YYYY-MM
		ValidMonth string `db:"valid_month" json:"validMonth"`
		// GmtCreate 创建时间
		GmtCreate string `db:"gmt_create" json:"gmtCreate"`
		// GmtModified 修改时间
		GmtModified string `db:"gmt_modified" json:"gmtModified"`
	}

	ExchangeRateXml struct {
		XmlName    xml.Name  `xml:"publicerenKoersen"`
		UpdateInfo UpdateXml `xml:"update"`
		Rates      []RateXml `xml:"douaneMaandwisselkoers"`
	}

	UpdateXml struct {
		Year  string `xml:"jaar"`
		Month string `xml:"maand"`
	}

	// RateXml 对应页面两列：1 euro = vreemde valuta / 1 vreemde valuta = euro
	RateXml struct {
		Currency      string `xml:"muntCode"`
		Description   string `xml:"muntSoort"`              // Valuta
		RateForeign   string `xml:"tariefInVreemdeValuta"`  // 1 euro = vreemde valuta
		RateInEuro    string `xml:"tariefInEuro"`           // 1 vreemde valuta = euro
	}
)
