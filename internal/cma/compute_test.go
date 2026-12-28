package cma

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"
)

const lakh = Paise(1_00_000 * 100)

// example is the made-up worked example on the docs page, one projected year,
// worked by hand there:
//
//	TCA 80 L, OCL 25 L, TCL 60 L → WCG 55 L, NWC 20 L
//	min NWC 25% × (80 − 4 export) = 19 L; item 6 = 36 L; item 7 = 35 L; MPBF 35 L
//	turnover 200 L: requirement 50 L, margin 10 L; 50 − NWC 20 = 30 L; bank finance lower of 40 and 30 = 30 L
//	current ratio 80/60 = 1.33; TOL/TNW 81/44 = 1.84; DSCR 26.5/7 = 3.79
func example() Year {
	l := func(x float64) Paise { return Paise(x*100) * lakh / 100 }
	return Year{ID: "y1", Label: "FY 2026-27", End: "2027-03-31", Kind: Projected, Months: 12, Values: map[string]Paise{
		"sales_dom": l(180), "sales_exp": l(20),
		"rm": l(110), "spares": l(2), "power": l(6), "labour": l(12), "mfg_other": l(5), "dep": l(4),
		"open_rm": l(14), "open_sip": l(5), "open_fg": l(10),
		"sga": l(30), "int_wc": l(6), "int_tl": l(3), "oth_inc": l(1), "tax": l(6.5), "tl_repay": l(4),
		"bank_wc": l(35), "creditors": l(15), "adv_cust": l(2), "prov_tax": l(1), "statutory": l(1), "tl_current": l(4), "ocl_other": l(2),
		"tl": l(16), "promoter": l(5),
		"capital": l(20), "gen_res": l(5), "pl_surplus": l(20),
		"cash": l(4), "inv_st": l(2), "recv_dom": l(30), "recv_exp": l(4),
		"stock_rm": l(15), "stock_sip": l(6), "stock_fg": l(12), "stock_spares": l(1),
		"adv_supp": l(2), "adv_tax": l(1), "ca_other": l(3),
		"gross_block": l(60), "acc_dep": l(20), "nc_other": l(5), "intangibles": l(1),
	}}
}

func fileWith(years ...Year) *File {
	f := New()
	f.Years = years
	f.Normalise()
	return f
}

func TestWorkedExampleMatchesHandCalculation(t *testing.T) {
	a := Analyse(fileWith(example()))
	y := a.Years[0]
	want := map[string][2]Paise{
		"net sales": {y.NetSales, 200 * lakh}, "cost of production": {y.COP, 138 * lakh}, "cost of sales": {y.COS, 136 * lakh},
		"operating profit": {y.OPBI, 34 * lakh}, "PBT": {y.PBT, 26 * lakh}, "PAT": {y.PAT, 1950 * lakh / 100},
		"purchases": {y.Purchases, 111 * lakh}, "TCA": {y.TCA, 80 * lakh}, "OCL": {y.OCL, 25 * lakh}, "TCL": {y.TCL, 60 * lakh},
		"total assets": {y.TotalAssets, 126 * lakh}, "total liabilities": {y.TotalLiab, 126 * lakh}, "TNW": {y.TNW, 44 * lakh},
		"WCG": {y.WCG, 55 * lakh}, "min NWC": {y.MinNWC, 19 * lakh}, "item 6": {y.Item6, 36 * lakh}, "item 7": {y.Item7, 35 * lakh},
		"MPBF": {y.MPBF, 35 * lakh}, "shortfall": {y.NWCShortfall, 0}, "turnover requirement": {y.TReq, 50 * lakh},
		"turnover margin": {y.TMargin, 10 * lakh}, "turnover item 4": {y.TMinShare, 40 * lakh}, "req less NWC": {y.TReqLessNWC, 30 * lakh}, "turnover bank finance": {y.TBank, 30 * lakh},
	}
	for name, pair := range want {
		if pair[0] != pair[1] {
			t.Errorf("%s = %s, want %s", name, pair[0].Rupees(), pair[1].Rupees())
		}
	}
	cells := map[string][2]string{
		"current ratio": {y.CurrentRatio.Text, "1.33"}, "TOL/TNW": {y.TOLTNW.Text, "1.84"}, "TL/TNW": {y.TLTNW.Text, "0.48"},
		"DSCR": {y.DSCR.Text, "3.79"}, "RM months": {y.Hold["rm"].Text, "1.64"}, "SIP months": {y.Hold["sip"].Text, "0.52"},
		"FG months": {y.Hold["fg"].Text, "1.06"}, "receivables": {y.Hold["recv_dom"].Text, "2.00"}, "export recv": {y.Hold["recv_exp"].Text, "2.40"},
		"creditors": {y.Hold["creditors"].Text, "1.62"}, "spares": {y.Hold["spares"].Text, "6.00"}, "avg DSCR": {a.AvgDSCR.Text, "3.79"},
	}
	for name, pair := range cells {
		if pair[0] != pair[1] {
			t.Errorf("%s = %q, want %q", name, pair[0], pair[1])
		}
	}
	if y.CurrentRatio.Flag != "" || y.DSCR.Flag != "" {
		t.Error("with no benchmark set there must be no verdict")
	}
}

// Hazard 1: a balance sheet that does not balance must never look finished.
func TestUnbalancedYearMakesEverythingDraft(t *testing.T) {
	y := example()
	y.Values["cash"] += 12345 // Rs 123.45 too much cash
	f := fileWith(y)
	f.Params.Confirm(f.Params.Fingerprint(), time.Now())
	r := BuildReport(f, time.Now())
	if !r.Draft || len(r.DraftReasons) != 1 || !strings.Contains(r.DraftReasons[0], "does not balance") || !strings.Contains(r.DraftReasons[0], "-123.45") {
		t.Fatalf("draft reasons: %v", r.DraftReasons)
	}
	diff := findRow(t, r, "balance", "49.").Cells[0]
	if diff.Flag != "bad" || diff.Text != "-123.45" {
		t.Errorf("difference cell %+v", diff)
	}
	// Balanced and confirmed: not a draft.
	f = fileWith(example())
	f.Params.Confirm(f.Params.Fingerprint(), time.Now())
	if r := BuildReport(f, time.Now()); r.Draft {
		t.Errorf("a balanced, confirmed file is a draft: %v", r.DraftReasons)
	}
}

// Hazard 2: the bank's parameters are unconfirmed until the operator confirms
// exactly the set in use, and any change clears it.
func TestParameterConfirmation(t *testing.T) {
	f := fileWith(example())
	if r := BuildReport(f, time.Now()); !r.Draft || !strings.Contains(strings.Join(r.DraftReasons, " "), "not been confirmed") {
		t.Fatalf("unconfirmed parameters did not make a draft: %v", r.DraftReasons)
	}
	shown := f.Params.Fingerprint()
	f.Params.TandonMarginBP = 2000 // changed in another window after the screen was drawn
	if err := f.Params.Confirm(shown, time.Now()); err == nil {
		t.Fatal("a stale screen confirmed a parameter set it never showed")
	}
	if err := f.Params.Confirm(f.Params.Fingerprint(), time.Now()); err != nil || !f.Params.Confirmed() {
		t.Fatal("confirming the current set failed")
	}
	f.Params.MinDSCR = "1.25"
	if f.Params.Confirmed() {
		t.Fatal("a changed parameter set still reads as confirmed")
	}
}

func TestMethodsAreSeparateAndFollowParameters(t *testing.T) {
	f := fileWith(example())
	f.Params.ExcludeExportRecv = false
	y := Analyse(f).Years[0]
	if y.MinNWC != 20*lakh { // 25% of the whole 80 L
		t.Errorf("min NWC with export receivables included = %s", y.MinNWC.Rupees())
	}
	if y.TBank != 30*lakh {
		t.Error("the turnover method must not move with the second-method margin")
	}
	f.Params.TurnoverCapPaise = 29 * lakh
	y = Analyse(f).Years[0]
	if y.TBankCell.Flag != "warn" || !strings.Contains(y.TBankCell.Note, "limit") {
		t.Errorf("a result above the turnover-method ceiling is not flagged: %+v", y.TBankCell)
	}
	// NWC short of the margin: MPBF falls to item 6 and the shortfall shows.
	v := example()
	v.Values["bank_wc"] += 5 * lakh
	v.Values["cash"] += 5 * lakh // borrowed short, held as cash: NWC unchanged
	v.Values["tl"] -= 3 * lakh
	v.Values["creditors"] += 3 * lakh // a term loan replaced by creditors: NWC down 3 L
	y = Analyse(fileWith(v)).Years[0]
	if y.NWC != 17*lakh || y.MinNWC != 2025*lakh/100 || y.NWCShortfall != 325*lakh/100 {
		t.Errorf("NWC %s min %s shortfall %s", y.NWC.Rupees(), y.MinNWC.Rupees(), y.NWCShortfall.Rupees())
	}
	if y.MPBF != y.Item6 || y.Item6 >= y.Item7 {
		t.Errorf("MPBF should be item 6 when NWC is short: %s %s %s", y.MPBF.Rupees(), y.Item6.Rupees(), y.Item7.Rupees())
	}
	if y.BankOverMPBF <= 0 {
		t.Error("borrowings above MPBF not shown")
	}
}

// Hazard 4: a ratio with no meaningful denominator says so, never a number.
func TestUndefinedRatiosSayWhy(t *testing.T) {
	y := example()
	delete(y.Values, "tl_repay")
	delete(y.Values, "int_tl")
	y.Values["int_wc"] += 3 * lakh
	c := Analyse(fileWith(y)).Years[0]
	if c.DSCR.Kind != "na" || !strings.Contains(c.DSCR.Text, "no term-loan principal or interest") {
		t.Errorf("DSCR with no debt service: %+v", c.DSCR)
	}
	// Negative tangible net worth: losses wipe out the owners' stake.
	y = example()
	y.Values["pl_surplus"] = -30 * lakh
	y.Values["promoter"] += 50 * lakh // the hole is funded by promoter loans: still balances
	c = Analyse(fileWith(y)).Years[0]
	if c.Diff != 0 {
		t.Fatalf("fixture does not balance: %s", c.Diff.Rupees())
	}
	if c.TOLTNW.Kind != "na" || c.TOLTNW.Flag != "bad" || !strings.Contains(c.TOLTNW.Text, "negative") {
		t.Errorf("TOL/TNW on negative TNW: %+v", c.TOLTNW)
	}
	// The bank's choice to count promoter loans as net worth turns it positive, and says so.
	f := fileWith(y)
	f.Params.PromoterAsQuasi = true
	a := Analyse(f)
	if a.Years[0].TOLTNW.Kind != "ratio" || a.Years[0].TNWForRatio != 49*lakh {
		t.Errorf("quasi-equity: %+v %s", a.Years[0].TOLTNW, a.Years[0].TNWForRatio.Rupees())
	}
	if !hasCheck(a, "info", "counted as net worth") {
		t.Error("the quasi-equity choice is not stated")
	}
	// A holding period with no base is not nought.
	y = example()
	delete(y.Values, "sales_exp")
	delete(y.Values, "recv_exp")
	y.Values["sales_dom"] += 20 * lakh
	y.Values["recv_dom"] += 4 * lakh
	c = Analyse(fileWith(y)).Years[0]
	if c.Hold["recv_exp"].Kind != "na" {
		t.Errorf("export holding with no export sales: %+v", c.Hold["recv_exp"])
	}
}

func TestBenchmarksOnlyWhenSet(t *testing.T) {
	f := fileWith(example())
	f.Params.MinCurrentRatio, f.Params.MinDSCR, f.Params.MaxTOLTNW = "1.33", "4", "1.5"
	y := Analyse(f).Years[0]
	if y.CurrentRatio.Flag != "ok" || y.DSCR.Flag != "bad" || y.TOLTNW.Flag != "bad" {
		t.Errorf("verdicts: CR %s DSCR %s TOL %s", y.CurrentRatio.Flag, y.DSCR.Flag, y.TOLTNW.Flag)
	}
	if !strings.Contains(y.DSCR.Note, "set by you") {
		t.Error("a verdict must say whose benchmark it is")
	}
}

func next(y Year, label, end string, kind string) Year {
	n := Year{ID: label, Label: label, End: end, Kind: kind, Months: 12, Values: map[string]Paise{}}
	for k, v := range y.Values {
		n.Values[k] = v
	}
	return n
}

// Hazard 6 and trap 16: the order years are typed in changes nothing.
func TestYearOrderDoesNotMatter(t *testing.T) {
	a := next(example(), "FY 2024-25", "2025-03-31", Audited)
	b := next(example(), "FY 2025-26", "2026-03-31", Estimated)
	b.Values["cash"] += 2 * lakh
	b.Values["pl_surplus"] += 2 * lakh
	c := next(example(), "FY 2026-27", "2027-03-31", Projected)
	inOrder, reversed := New(), New()
	id := 0
	newID := func() string { id++; return fmt.Sprint(id) }
	for _, y := range []Year{a, b, c} {
		y.ID = ""
		if err := inOrder.PutYear(y, newID); err != nil {
			t.Fatal(err)
		}
	}
	for _, y := range []Year{c, a, b} {
		y.ID = ""
		if err := reversed.PutYear(y, newID); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	r1, r2 := BuildReport(inOrder, now), BuildReport(reversed, now)
	if fmt.Sprint(r1.Tables) != fmt.Sprint(r2.Tables) {
		t.Fatal("entering the years in another order changed the forms")
	}
	if r1.Tables[5].Columns[0].Label != "FY 2025-26" || r1.Tables[5].Columns[0].Sub != "change from FY 2024-25" {
		t.Errorf("fund-flow columns: %+v", r1.Tables[5].Columns)
	}
	if err := inOrder.PutYear(Year{Label: "dup", End: "2026-03-31", Kind: Audited, Months: 12}, newID); err == nil {
		t.Error("two years with one balance-sheet date were accepted")
	}
}

// Hazard 3 and trap 20: one figure typed in two places is flagged when they differ.
func TestLookAlikeFiguresAreFlagged(t *testing.T) {
	a := next(example(), "FY 2025-26", "2026-03-31", Audited)
	b := next(example(), "FY 2026-27", "2027-03-31", Projected)
	b.Values["open_rm"] = 99 * lakh // typed, but the earlier year's closing stock is used
	b.Values["tl_repay"] = 3 * lakh // last year showed 4 L due within one year
	an := Analyse(fileWith(a, b))
	if an.Years[1].OpenRM != 15*lakh {
		t.Errorf("opening RM = %s, want the earlier closing 15 L", an.Years[1].OpenRM.Rupees())
	}
	if !hasCheck(an, "warn", "is not used") || !hasCheck(an, "warn", "instalments due within one year") {
		t.Errorf("look-alikes not flagged: %+v", an.Checks)
	}
	// Trap 21: once an earlier year is added, the old first year's typed opening stock is no longer used, and says so.
	b2 := next(example(), "FY 2026-27", "2027-03-31", Projected)
	an = Analyse(fileWith(a, b2))
	if !hasCheck(an, "warn", "Opening stock of raw materials typed as Rs 14,00,000.00 is not used") {
		t.Errorf("stale opening stock not flagged: %+v", an.Checks)
	}
}

func TestYearSequenceWarnings(t *testing.T) {
	a := next(example(), "FY 2023-24", "2024-03-31", Projected)
	b := next(example(), "FY 2025-26", "2026-03-31", Audited)
	an := Analyse(fileWith(a, b))
	if !hasCheck(an, "warn", "does not start right after") {
		t.Error("a missing year between columns is not flagged")
	}
	if !hasCheck(an, "warn", "comes after") {
		t.Error("an audited year after a projection is not flagged")
	}
	part := example()
	part.Months = 6
	if !hasCheck(Analyse(fileWith(part)), "warn", "not annualised") {
		t.Error("a part-year period is not flagged")
	}
	only := next(example(), "FY 2024-25", "2025-03-31", Audited)
	if !hasCheck(Analyse(fileWith(only)), "warn", "no estimated or projected year") {
		t.Error("a file with no projection is not flagged")
	}
	if !hasCheck(Analyse(New()), "bad", "no years") {
		t.Error("an empty file reads as fine")
	}
}

// Fund flow: line 9 equals the change in the balance-sheet difference, and is
// nil whenever both years balance. Checked on random figures.
func TestFundFlowReconciles(t *testing.T) {
	rng := rand.New(rand.NewSource(667))
	for trial := 0; trial < 300; trial++ {
		years := make([]Year, 2)
		for i := range years {
			y := Year{Label: fmt.Sprint(i), End: fmt.Sprintf("202%d-03-31", i+4), Kind: Audited, Months: 12, Values: map[string]Paise{}}
			for _, in := range Inputs {
				if rng.Intn(3) > 0 {
					y.Values[in.Key] = Paise(rng.Int63n(int64(500 * lakh)))
				}
			}
			if trial%2 == 0 { // make it balance by the P&L surplus
				c := &Computed{Year: y, Hold: map[string]Cell{}}
				computeYear(c, nil, DefaultParams())
				y.Values["pl_surplus"] -= c.Diff
			}
			years[i] = y
		}
		a := Analyse(fileWith(years...))
		f := a.Flows[0]
		want := a.Years[1].Diff - a.Years[0].Diff
		if f.Unreconciled != want {
			t.Fatalf("trial %d: unreconciled %s, change in difference %s", trial, f.Unreconciled.Rupees(), want.Rupees())
		}
		if trial%2 == 0 && f.Unreconciled != 0 {
			t.Fatalf("trial %d: balanced years do not reconcile", trial)
		}
		if f.LTSurplus-(a.Years[1].NWC-a.Years[0].NWC) != want {
			t.Fatalf("trial %d: long-term surplus is not the change in NWC", trial)
		}
	}
}

func TestParseYearRefusesEveryBadLineAtOnce(t *testing.T) {
	_, err := ParseYear(YearInput{Label: "FY 2026-27", End: "2027-03-31", Kind: Projected, Months: 12,
		Values: map[string]string{"cash": "1,5", "creditors": "80,50", "rm": "-10", "pl_surplus": "-1,00,000", "sales_dom": "", "nope": "1"}})
	fe, ok := err.(FieldErrors)
	if !ok || len(fe) != 4 {
		t.Fatalf("want 4 field errors, got %v", err)
	}
	if _, err := ParseYear(YearInput{Label: "x", End: "2027-03-31", Kind: "Projected — next year", Months: 12}); err == nil {
		t.Error("an unknown kind (an option's label text) was accepted")
	}
	y, err := ParseYear(YearInput{Label: "x", End: "2027-03-31", Kind: Audited, Months: 12, Values: map[string]string{"pl_surplus": "-1,00,000", "cash": "0", "rm": " "}})
	if err != nil || y.Values["pl_surplus"] != -1_00_000*100 || len(y.Values) != 1 {
		t.Errorf("got %+v %v", y.Values, err)
	}
}

func findRow(t *testing.T, r Report, table, prefix string) Row {
	t.Helper()
	for _, tb := range r.Tables {
		if tb.ID != table {
			continue
		}
		for _, rw := range tb.Rows {
			if strings.HasPrefix(rw.Label, prefix) {
				return rw
			}
		}
	}
	t.Fatalf("no row %q in %s", prefix, table)
	return Row{}
}

func hasCheck(a Analysis, level, text string) bool {
	for _, c := range a.Checks {
		if c.Level == level && strings.Contains(c.Text, text) {
			return true
		}
	}
	return false
}

// The docs page's second check: the example with the audited year before it,
// the same figures typed in the browser run. Fund flow by hand: sources 23.5
// (PAT 19.5 + depreciation 4), uses 16.5 (term liabilities down 4, gross block
// up 8, drawings 4.5), surplus 7; gap up 10; deficit 3; bank borrowings up 3.
func TestWorkedExampleFundFlow(t *testing.T) {
	l := func(x float64) Paise { return Paise(x*100) * lakh / 100 }
	earlier := Year{ID: "y0", Label: "FY 2025-26", End: "2026-03-31", Kind: Audited, Months: 12, Values: map[string]Paise{
		"sales_dom": l(150), "sales_exp": l(15), "rm": l(90), "spares": l(2), "power": l(5), "labour": l(10), "mfg_other": l(4), "dep": l(3.5),
		"open_rm": l(12), "open_sip": l(4), "open_fg": l(9), "sga": l(26), "int_wc": l(5), "int_tl": l(3.5), "oth_inc": l(0.5), "tax": l(4.5), "tl_repay": l(4),
		"bank_wc": l(32), "creditors": l(13), "adv_cust": l(2), "prov_tax": l(1), "statutory": l(1), "tl_current": l(4), "ocl_other": l(2), "tl": l(20), "promoter": l(5),
		"capital": l(20), "gen_res": l(5), "pl_surplus": l(5), "cash": l(3), "inv_st": l(2), "recv_dom": l(25), "recv_exp": l(3),
		"stock_rm": l(14), "stock_sip": l(5), "stock_fg": l(10), "stock_spares": l(1), "adv_supp": l(2), "adv_tax": l(1), "ca_other": l(2),
		"gross_block": l(52), "acc_dep": l(16), "nc_other": l(5), "intangibles": l(1),
	}}
	later := example()
	for _, k := range []string{"open_rm", "open_sip", "open_fg"} {
		delete(later.Values, k)
	}
	a := Analyse(fileWith(later, earlier))
	f := a.Flows[0]
	got := []Paise{f.Sources, f.Uses, f.UseCapital, f.LTSurplus, f.DeltaWCG, f.NetSurplus, f.DeltaBank, f.Unreconciled}
	want := []Paise{l(23.5), l(16.5), l(4.5), l(7), l(10), l(-3), l(3), 0}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("fund-flow figure %d = %s, want %s", i, got[i].Rupees(), want[i].Rupees())
		}
	}
	if e := a.Years[0]; e.MPBF != l(28.75) || e.CurrentRatio.Text != "1.24" || e.TOLTNW.Text != "2.76" || e.DSCR.Text != "2.80" {
		t.Errorf("earlier year: MPBF %s CR %s TOL %s DSCR %s", e.MPBF.Rupees(), e.CurrentRatio.Text, e.TOLTNW.Text, e.DSCR.Text)
	}
	for _, c := range a.Checks {
		if c.Level == "warn" {
			t.Errorf("unexpected warning: %s", c.Text)
		}
	}
}

// Review: the turnover method's bank finance is the lower of (requirement −
// margin) and (requirement − actual NWC). RBI/2005-06/112, Annexure I (iv):
// NWC above the 5% margin "should be reckoned for assessing the extent of the
// bank finance". Showing 20% regardless overstated the limit.
func TestTurnoverMethodReckonsSurplusNetWorkingCapital(t *testing.T) {
	for _, c := range []struct {
		name      string
		extraNWC  Paise // moved from bank borrowings into capital: NWC up, balance kept
		wantBank  Paise
		wantShort Paise
	}{
		{"NWC 20 L, above the 10 L margin: 50 − 20", 0, 30 * lakh, 0},
		{"NWC 30 L: 50 − 30", 10 * lakh, 20 * lakh, 0},
		{"NWC exactly 10 L, the margin: both give 40", -10 * lakh, 40 * lakh, 0},
		{"NWC 6 L, short of the margin: 40, shortfall 4", -14 * lakh, 40 * lakh, 4 * lakh},
	} {
		y := example()
		y.Values["capital"] += c.extraNWC
		y.Values["bank_wc"] -= c.extraNWC
		got := Analyse(fileWith(y)).Years[0]
		if got.TBank != c.wantBank || got.TShortfall != c.wantShort {
			t.Errorf("%s: bank finance %s, shortfall %s; want %s and %s", c.name, got.TBank.Rupees(), got.TShortfall.Rupees(), c.wantBank.Rupees(), c.wantShort.Rupees())
		}
		r := BuildReport(fileWith(y), time.Now())
		if cell := findRow(t, r, "turnover", "8.").Cells[0]; cell.Text != c.wantBank.Rupees() {
			t.Errorf("%s: the report's line 8 reads %s", c.name, cell.Text)
		}
	}
}

// Review: the workbook writes a percentage as a bare number, so the unit has
// to be in the row label, or 11.11% of sales growth reads as Rs 11.11.
func TestEveryPercentageRowSaysPercent(t *testing.T) {
	prev, cur := example(), example()
	prev.ID, prev.Label, prev.End, prev.Kind = "y0", "FY 2025-26", "2026-03-31", Estimated
	prev.Values["sales_dom"] -= 20 * lakh
	r := BuildReport(fileWith(prev, cur), time.Now())
	for _, tb := range r.Tables {
		for _, rw := range tb.Rows {
			for _, c := range rw.Cells {
				if c.Kind == "pct" && !strings.Contains(rw.Label, "%") {
					t.Errorf("%s: %q holds a percentage but its label has no %%", tb.ID, rw.Label)
				}
			}
		}
	}
}

// Review: in a loss year "retained profit as % of net profit" read 100%.
func TestRetainedShareIsNotDefinedInALossYear(t *testing.T) {
	y := example()
	y.Values["tax"] += 30 * lakh        // PBT 26 L, tax 36.5 L: a loss
	y.Values["pl_surplus"] -= 30 * lakh // balance sheet still balances
	y.Values["div"] = 1 * lakh
	r := BuildReport(fileWith(y), time.Now())
	if c := findRow(t, r, "operating", "17.").Cells[0]; c.Kind != "na" {
		t.Errorf("a loss year shows a retained share: %+v", c)
	}
}
