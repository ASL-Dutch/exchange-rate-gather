package service

import (
	"testing"
	"time"
)

func TestRateFitsDecimal10_6(t *testing.T) {
	if !rateFitsDecimal10_6(9999.999999) {
		t.Fatal("9999.999999 should fit")
	}
	if rateFitsDecimal10_6(30484) {
		t.Fatal("30484 should not fit DECIMAL(10,6)")
	}
}

func TestParseValidMonthLoose(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
		ok   bool
	}{
		{"2026-7", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), true},
		{"2026-07", time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), true},
		{"bad", time.Time{}, false},
	}
	for _, c := range cases {
		got, ok := parseValidMonthLoose(c.in)
		if ok != c.ok || !got.Equal(c.want) {
			t.Fatalf("%q: got (%v,%v) want (%v,%v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestBackfillUnknownMode(t *testing.T) {
	err := Backfill("2026-01", "2026-01", "nope")
	if err == nil {
		t.Fatal("expected error for unknown mode")
	}
}
