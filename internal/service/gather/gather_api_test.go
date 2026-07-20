package gather

import (
	"os"
	"testing"
)

// ponytail: 用 case XML 断言双向落库形态；ceiling=仅解析、不打网；升级=接入真实 API 集成测
func TestParseExchangeRateFromXmlBody_Bidirectional(t *testing.T) {
	body, err := os.ReadFile("../../../tmp/case/wisselkoersen202607.xml")
	if err != nil {
		t.Fatalf("read case xml: %v", err)
	}
	rates, err := parseExchangeRateFromXmlBody(string(body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(rates) < 2 || len(rates)%2 != 0 {
		t.Fatalf("want even pair count, got %d", len(rates))
	}

	var eurUSD, usdEUR *struct {
		rate float64
		desc string
	}
	for i := range rates {
		r := &rates[i]
		if r.ValidMonth != "2026-07" {
			t.Fatalf("valid_month want 2026-07, got %q", r.ValidMonth)
		}
		if r.CurrencySrc == "EUR" && r.CurrencyDst == "USD" {
			eurUSD = &struct {
				rate float64
				desc string
			}{r.Rate, r.CurrencyDstDescription}
		}
		if r.CurrencySrc == "USD" && r.CurrencyDst == "EUR" {
			usdEUR = &struct {
				rate float64
				desc string
			}{r.Rate, r.CurrencyDstDescription}
		}
	}
	if eurUSD == nil || usdEUR == nil {
		t.Fatal("missing EUR↔USD pair")
	}
	if eurUSD.desc != "1 euro = USD" {
		t.Fatalf("EUR→USD description want %q, got %q", "1 euro = USD", eurUSD.desc)
	}
	if usdEUR.desc != "1 USD = euro" {
		t.Fatalf("USD→EUR description want %q, got %q", "1 USD = euro", usdEUR.desc)
	}
	// 页面：1 USD ≈ 0.85… EUR；允许与 1/eurToUSD 接近
	if usdEUR.rate <= 0 || eurUSD.rate <= 0 {
		t.Fatalf("rates must be positive: eur→usd=%v usd→eur=%v", eurUSD.rate, usdEUR.rate)
	}
	prod := eurUSD.rate * usdEUR.rate
	if prod < 0.99 || prod > 1.01 {
		t.Fatalf("eurToUSD * usdToEUR should ≈1, got %v (%v * %v)", prod, eurUSD.rate, usdEUR.rate)
	}
}

func TestFormatValidMonth(t *testing.T) {
	if got := FormatValidMonth("2026", "7"); got != "2026-07" {
		t.Fatalf("got %q", got)
	}
	if got := FormatValidMonth("2026", "07"); got != "2026-07" {
		t.Fatalf("got %q", got)
	}
}
