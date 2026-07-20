package service

import "testing"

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
