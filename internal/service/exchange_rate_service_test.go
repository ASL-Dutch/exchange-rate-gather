package service

import "testing"

func TestRateFitsDecimal10_6(t *testing.T) {
	if !rateFitsDecimal10_6(9999.999999) {
		t.Fatal("9999.999999 should fit")
	}
	if rateFitsDecimal10_6(30484) {
		t.Fatal("30484 should not fit DECIMAL(10,6)")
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
