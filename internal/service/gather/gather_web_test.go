package gather

import (
	"strings"
	"testing"
)

// 模拟海关页面现行结构：Valuta | Muntcode | Bron | 1 euro=外币 | 1 外币=euro
const sampleWebHTMLWithBron = `
<figure class="wp-block-table">
<table>
<thead><tr>
  <th>Valuta</th><th>Muntcode</th><th>Bron</th>
  <th>1 euro = vreemde valuta</th><th>1 vreemde valuta = euro</th>
</tr></thead>
<tbody>
<tr>
  <td>U.S.A. - DOLLAR</td><td>USD</td><td></td>
  <td>1,0968</td><td>0,91174325</td>
</tr>
<tr>
  <td>CHINA - R.M.B. YUAN</td><td>CNY</td><td></td>
  <td>7,3126</td><td>0,13675027</td>
</tr>
</tbody>
</table>
</figure>
`

func TestParseExchangeRatesFromHTML_WrongRateSelector_ErrorsWithHint(t *testing.T) {
	_, err := parseExchangeRatesFromHTML(
		sampleWebHTMLWithBron, "2026", "12",
		".wp-block-table > table tr",
		"td:nth-child(2)",
		"td:nth-child(3)", // Bron，空
	)
	if err == nil {
		t.Fatal("want error when rate-selector hits empty Bron column")
	}
	msg := err.Error()
	for _, want := range []string{"0 rates", "td:nth-child(3)", "matched"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("error should mention %q, got: %v", want, err)
		}
	}
}

func TestParseExchangeRatesFromHTML_CorrectRateSelector_ParsesUSD(t *testing.T) {
	rates, err := parseExchangeRatesFromHTML(
		sampleWebHTMLWithBron, "2026", "12",
		".wp-block-table > table tr",
		"td:nth-child(2)",
		"td:nth-child(4)",
	)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var eurUSD, usdEUR float64
	for _, r := range rates {
		if r.ValidMonth != "2026-12" {
			t.Fatalf("valid_month=%q", r.ValidMonth)
		}
		if r.CurrencySrc == "EUR" && r.CurrencyDst == "USD" {
			eurUSD = r.Rate
		}
		if r.CurrencySrc == "USD" && r.CurrencyDst == "EUR" {
			usdEUR = r.Rate
		}
	}
	if eurUSD < 1.09 || eurUSD > 1.10 {
		t.Fatalf("EUR→USD=%v", eurUSD)
	}
	if usdEUR <= 0 || eurUSD*usdEUR < 0.99 || eurUSD*usdEUR > 1.01 {
		t.Fatalf("pair product=%v (eur=%v usd=%v)", eurUSD*usdEUR, eurUSD, usdEUR)
	}
}

func TestParseExchangeRatesFromHTML_NoTableMatch_Errors(t *testing.T) {
	_, err := parseExchangeRatesFromHTML(
		`<html><body><p>no table</p></body></html>`, "2026", "12",
		".wp-block-table > table tr",
		"td:nth-child(2)",
		"td:nth-child(4)",
	)
	if err == nil {
		t.Fatal("want error when table selector matches nothing")
	}
	if !strings.Contains(err.Error(), "0 rates") {
		t.Fatalf("got: %v", err)
	}
}
