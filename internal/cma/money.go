// Package cma builds Credit Monitoring Arrangement data — the operating
// statement, balance-sheet analysis, comparative current assets and
// liabilities, the two working-capital assessments, the fund flow and the
// ratios — from figures a small business types in for each year.
//
// Every amount is an integer number of paise. Nothing here uses a binary
// float for money: percentages are basis points, ratios are exact fractions,
// and the one rounding step is half away from zero, to the paisa for amounts
// and to two decimals for ratios.
package cma

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Paise is an amount in Indian paise (one hundredth of a rupee).
type Paise int64

// MaxRupees is the largest amount one field accepts: one lakh crore. It keeps
// every sum of sixty fields far inside int64 and catches a slip of the keyboard.
const MaxRupees = 1_000_000_000_000

var (
	plainDigits   = regexp.MustCompile(`^[0-9]+$`)
	international = regexp.MustCompile(`^[0-9]{1,3}(,[0-9]{3})+$`)
	indian        = regexp.MustCompile(`^[0-9]{1,2}(,[0-9]{2})*,[0-9]{3}$`)
)

// ParseRupees reads an amount typed in rupees. A comma is accepted only as a
// well-formed thousands separator, in Indian (1,00,000) or international
// (100,000) grouping; "1,5", "1,00,00" and "80,50" are refused rather than
// read as 15, 10,000 or 8,050. At most two decimals are kept, never rounded.
func ParseRupees(raw string, allowNegative bool) (Paise, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSpace(strings.TrimPrefix(s, "₹"))
	if s == "" {
		return 0, errors.New("nothing was typed")
	}
	negative := false
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "−") {
		negative = true
		s = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(s, "-"), "−"))
	}
	whole, frac, hasDot := strings.Cut(s, ".")
	if hasDot && (frac == "" || len(frac) > 2 || !plainDigits.MatchString(frac)) {
		return 0, fmt.Errorf("%q: write paise as at most two digits after one decimal point", raw)
	}
	if strings.Contains(whole, ",") {
		if !international.MatchString(whole) && !indian.MatchString(whole) {
			return 0, fmt.Errorf("%q: a comma is read only as a thousands separator, as in 1,00,000 or 100,000; write a decimal with a point", raw)
		}
		whole = strings.ReplaceAll(whole, ",", "")
	}
	if !plainDigits.MatchString(whole) {
		return 0, fmt.Errorf("%q is not an amount in rupees", raw)
	}
	whole = strings.TrimLeft(whole, "0")
	if len(whole) > 13 {
		return 0, fmt.Errorf("%q is more than one lakh crore rupees", raw)
	}
	var rupees int64
	for _, c := range whole {
		rupees = rupees*10 + int64(c-'0')
	}
	if rupees > MaxRupees {
		return 0, fmt.Errorf("%q is more than one lakh crore rupees", raw)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	paise := rupees*100 + int64(frac[0]-'0')*10 + int64(frac[1]-'0')
	if negative && paise != 0 {
		if !allowNegative {
			return 0, fmt.Errorf("%q: this line cannot be negative", raw)
		}
		paise = -paise
	}
	return Paise(paise), nil
}

// Rupees formats an amount with Indian digit grouping and two decimals, with
// no currency sign: 1234567.8 rupees is "12,34,567.80".
func (p Paise) Rupees() string {
	v := int64(p)
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	whole := fmt.Sprintf("%d", v/100)
	if len(whole) > 3 {
		head, tail := whole[:len(whole)-3], whole[len(whole)-3:]
		var groups []string
		for len(head) > 2 {
			groups = append([]string{head[len(head)-2:]}, groups...)
			head = head[:len(head)-2]
		}
		groups = append([]string{head}, groups...)
		whole = strings.Join(groups, ",") + "," + tail
	}
	return fmt.Sprintf("%s%s.%02d", sign, whole, v%100)
}

// Plain is the amount as a plain decimal in rupees, "1234567.80", which a
// spreadsheet reads as a number without guessing at grouping.
func (p Paise) Plain() string {
	v := int64(p)
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

// Lakh is the amount in lakh of rupees to two decimals, rounded half away
// from zero, the unit a bank's own sheets are usually drawn in.
func (p Paise) Lakh() string {
	return Ratio{Num: big.NewInt(int64(p)), Den: big.NewInt(10_000_000)}.Fixed2()
}

// Percent applies a rate in basis points (2500 = 25.00 per cent) and rounds
// half away from zero to the paisa.
func Percent(p Paise, bp int) Paise {
	n := new(big.Int).Mul(big.NewInt(int64(p)), big.NewInt(int64(bp)))
	return Paise(divRound(n, big.NewInt(10_000)).Int64())
}

// divRound divides and rounds half away from zero.
func divRound(n, d *big.Int) *big.Int {
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(n, d, r)
	twice := new(big.Int).Abs(r)
	twice.Mul(twice, big.NewInt(2))
	if twice.Cmp(new(big.Int).Abs(d)) >= 0 {
		if (n.Sign() < 0) != (d.Sign() < 0) {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q
}

// Ratio is an exact fraction. A zero denominator is legal and means the ratio
// is not defined; callers say why instead of printing a number.
type Ratio struct{ Num, Den *big.Int }

// NewRatio builds num/den from two amounts.
func NewRatio(num, den Paise) Ratio {
	return Ratio{Num: big.NewInt(int64(num)), Den: big.NewInt(int64(den))}
}

// Defined reports whether the denominator is non-zero.
func (r Ratio) Defined() bool { return r.Den != nil && r.Den.Sign() != 0 }

// Fixed2 is the value to two decimals, rounded half away from zero.
func (r Ratio) Fixed2() string { return r.scaled(100, 2) }

// Pct2 is the value as a percentage to two decimals.
func (r Ratio) Pct2() string { return r.scaled(10_000, 2) }

func (r Ratio) scaled(scale int64, decimals int) string {
	if !r.Defined() {
		return ""
	}
	n := new(big.Int).Mul(r.Num, big.NewInt(scale))
	q := divRound(n, r.Den)
	sign := ""
	if q.Sign() < 0 {
		sign = "-"
		q.Abs(q)
	}
	s := q.String()
	for len(s) <= decimals {
		s = "0" + s
	}
	return sign + s[:len(s)-decimals] + "." + s[len(s)-decimals:]
}

// Cmp compares the ratio with a decimal given in hundredths (133 = 1.33).
// It is only called on defined ratios.
func (r Ratio) Cmp(hundredths int64) int {
	left := new(big.Int).Mul(r.Num, big.NewInt(100))
	right := new(big.Int).Mul(r.Den, big.NewInt(hundredths))
	if r.Den.Sign() < 0 {
		return right.Cmp(left)
	}
	return left.Cmp(right)
}

// ParseHundredths reads a decimal with up to two places, "1.33" → 133, for a
// percentage or a ratio benchmark. Blank is an error the caller decides on.
func ParseHundredths(raw string) (int64, error) {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" {
		whole = "0"
	}
	if !plainDigits.MatchString(whole) || len(whole) > 6 || (hasDot && (frac == "" || len(frac) > 2 || !plainDigits.MatchString(frac))) {
		return 0, fmt.Errorf("%q is not a number with at most two decimals", raw)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	var v int64
	for _, c := range whole + frac {
		v = v*10 + int64(c-'0')
	}
	return v, nil
}

// Hundredths formats 133 as "1.33".
func Hundredths(v int64) string {
	return fmt.Sprintf("%d.%02d", v/100, v%100)
}
