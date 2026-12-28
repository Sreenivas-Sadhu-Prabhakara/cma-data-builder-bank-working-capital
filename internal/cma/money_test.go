package cma

import (
	"math/big"
	"strings"
	"testing"
)

func TestParseRupeesGroupings(t *testing.T) {
	good := map[string]Paise{
		"100000":         10_000_000,
		"1,00,000":       10_000_000, // Indian
		"100,000":        10_000_000, // international
		"12,34,567.89":   123_456_789,
		"1,234,567.89":   123_456_789,
		"₹ 5,000":        500_000,
		"12,345":         1_234_500,
		"0.5":            50,
		"  7.05 ":        705,
		"1,00,00,00,000": 1_000_000_000 * 100,
	}
	for raw, want := range good {
		got, err := ParseRupees(raw, false)
		if err != nil || got != want {
			t.Errorf("ParseRupees(%q) = %d, %v; want %d", raw, got, err, want)
		}
	}
	// Trap 25: a comma that is not a well-formed thousands separator is refused, not stripped.
	for _, raw := range []string{"1,5", "1,00,00", "80,50", "1,50", "10,0000", "1,000,00", ",100", "100,", "1.234", "1.", "12a", "", "1,234.5,6", "1 000"} {
		if got, err := ParseRupees(raw, false); err == nil {
			t.Errorf("ParseRupees(%q) = %d, want a refusal", raw, got)
		}
	}
	if _, err := ParseRupees("1,5", false); err == nil || !strings.Contains(err.Error(), `"1,5"`) {
		t.Errorf("the refusal should quote what was typed: %v", err)
	}
}

func TestParseRupeesSignAndSize(t *testing.T) {
	if _, err := ParseRupees("-500", false); err == nil {
		t.Error("a negative amount on a line that cannot be negative was accepted")
	}
	if got, err := ParseRupees("-5,000.50", true); err != nil || got != -500_050 {
		t.Errorf("got %d %v", got, err)
	}
	if got, err := ParseRupees("−20", true); err != nil || got != -2000 {
		t.Errorf("unicode minus: got %d %v", got, err)
	}
	if _, err := ParseRupees("10000000000000", false); err == nil {
		t.Error("more than one lakh crore was accepted")
	}
	if got, err := ParseRupees("1000000000000", false); err != nil || got != MaxRupees*100 {
		t.Errorf("exactly one lakh crore: %d %v", got, err)
	}
}

func TestRupeesFormat(t *testing.T) {
	cases := map[Paise]string{
		0: "0.00", 5: "0.05", 99_999: "999.99", 100_000: "1,000.00", 123_456_789: "12,34,567.89",
		-123_456_789: "-12,34,567.89", 1_000_000_000_00: "1,00,00,00,000.00",
	}
	for p, want := range cases {
		if got := p.Rupees(); got != want {
			t.Errorf("%d.Rupees() = %q, want %q", p, got, want)
		}
	}
	if got := Paise(-5).Plain(); got != "-0.05" {
		t.Errorf("Plain = %q", got)
	}
	if got := Paise(1_250_000_00).Lakh(); got != "12.50" {
		t.Errorf("Lakh = %q", got)
	}
}

func TestPercentRoundsHalfAwayFromZero(t *testing.T) {
	cases := []struct {
		p    Paise
		bp   int
		want Paise
	}{
		{2, 2500, 1},   // 0.5 paise rounds up
		{-2, 2500, -1}, // and away from zero when negative
		{1, 2500, 0},   // 0.25 paise rounds down
		{3, 2500, 1},   // 0.75 rounds up
		{8_000_000_00, 2500, 2_000_000_00},
		{MaxRupees * 100 * 60, 10_000, MaxRupees * 100 * 60}, // no overflow at the largest sums
	}
	for _, c := range cases {
		if got := Percent(c.p, c.bp); got != c.want {
			t.Errorf("Percent(%d, %d) = %d, want %d", c.p, c.bp, got, c.want)
		}
	}
}

func TestRatioRounding(t *testing.T) {
	r := func(n, d int64) Ratio { return Ratio{big.NewInt(n), big.NewInt(d)} }
	cases := map[string]string{
		r(1, 8).Fixed2():   "0.13",
		r(-1, 8).Fixed2():  "-0.13",
		r(4, 3).Fixed2():   "1.33",
		r(81, 44).Fixed2(): "1.84",
		r(53, 14).Fixed2(): "3.79",
		r(39, 400).Pct2():  "9.75",
		r(1, -8).Fixed2():  "-0.13",
		r(0, 5).Fixed2():   "0.00",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
	if r(1, 0).Defined() || r(1, 0).Fixed2() != "" {
		t.Error("a zero denominator must not produce a number")
	}
	if r(4, 3).Cmp(133) <= 0 || r(4, 3).Cmp(134) >= 0 || r(133, 100).Cmp(133) != 0 {
		t.Error("Cmp is wrong")
	}
	if r(-4, -3).Cmp(133) <= 0 {
		t.Error("Cmp with a negative denominator is wrong")
	}
}

func TestParseHundredths(t *testing.T) {
	for raw, want := range map[string]int64{"1.33": 133, "25": 2500, "25%": 2500, "0.5": 50, ".5": 50} {
		if got, err := ParseHundredths(raw); err != nil || got != want {
			t.Errorf("ParseHundredths(%q) = %d %v", raw, got, err)
		}
	}
	for _, raw := range []string{"1,33", "1.333", "-1", "abc", "1."} {
		if _, err := ParseHundredths(raw); err == nil {
			t.Errorf("ParseHundredths(%q) accepted", raw)
		}
	}
}
