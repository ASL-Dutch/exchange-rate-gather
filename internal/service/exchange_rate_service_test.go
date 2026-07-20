package service

import (
	"exchange-rate-gather/internal/model"
	"testing"
)

func exchangeRate(src, dst string) model.ExchangeRate {
	return model.ExchangeRate{CurrencySrc: src, CurrencyDst: dst}
}

func TestShouldSaveRate(t *testing.T) {
	dsts := "CNY,USD,GBP"
	cases := []struct {
		src, dst string
		want     bool
	}{
		{"EUR", "USD", true},
		{"USD", "EUR", true},
		{"EUR", "JPY", false},
		{"JPY", "EUR", false},
	}
	for _, c := range cases {
		rate := exchangeRate(c.src, c.dst)
		if got := shouldSaveRate(rate, dsts); got != c.want {
			t.Fatalf("%s→%s: want %v got %v", c.src, c.dst, c.want, got)
		}
	}
	if !shouldSaveRate(exchangeRate("EUR", "JPY"), "") {
		t.Fatal("empty dsts should save all")
	}
}

func TestParseValidMonthLoose(t *testing.T) {
	ym, ok := parseValidMonthLoose("2026-7")
	if !ok || ym.Format("2006-01") != "2026-07" {
		t.Fatalf("got %v ok=%v", ym, ok)
	}
	ym, ok = parseValidMonthLoose("2026-07")
	if !ok || ym.Format("2006-01") != "2026-07" {
		t.Fatalf("got %v ok=%v", ym, ok)
	}
}
