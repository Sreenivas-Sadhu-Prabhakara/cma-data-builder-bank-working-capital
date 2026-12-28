package cma

import (
	"fmt"
	"math/big"
	"time"
)

// Cell is one figure of a form, ready to show or export.
type Cell struct {
	Kind string `json:"kind"`           // money, ratio, pct, months, na, blank
	Text string `json:"text"`           // what a person reads
	Num  string `json:"num,omitempty"`  // a plain decimal a spreadsheet reads as a number
	Flag string `json:"flag,omitempty"` // bad, warn, ok
	Note string `json:"note,omitempty"`
}

// MoneyCell shows an amount in rupees.
func MoneyCell(p Paise) Cell { return Cell{Kind: "money", Text: p.Rupees(), Num: p.Plain()} }

// DiffCell shows the balance-sheet difference, loudly when it is not nil.
func DiffCell(p Paise) Cell {
	c := MoneyCell(p)
	if p != 0 {
		c.Flag = "bad"
		c.Note = "does not balance"
	}
	return c
}

// FlagIfPositive marks an amount that should be nil.
func FlagIfPositive(p Paise) Cell {
	c := MoneyCell(p)
	if p > 0 {
		c.Flag = "warn"
	}
	return c
}

// NA is a figure that cannot be worked out, with the reason in words.
func NA(why string) Cell { return Cell{Kind: "na", Text: "not defined: " + why} }

// RatioCell shows a ratio to two decimals, or why it has none.
func RatioCell(r Ratio, why string) Cell {
	if !r.Defined() {
		return NA(why)
	}
	v := r.Fixed2()
	return Cell{Kind: "ratio", Text: v, Num: v}
}

// PctCell shows a ratio as a percentage.
func PctCell(r Ratio, why string) Cell {
	if !r.Defined() {
		return NA(why)
	}
	v := r.Pct2()
	return Cell{Kind: "pct", Text: v + "%", Num: v}
}

func monthsCell(amount Paise, months int, base Paise, what string) Cell {
	if base <= 0 {
		return NA("no " + what + " in this period")
	}
	r := Ratio{Num: new(big.Int).Mul(big.NewInt(int64(amount)), big.NewInt(int64(months))), Den: big.NewInt(int64(base))}
	v := r.Fixed2()
	return Cell{Kind: "months", Text: v, Num: v}
}

// Computed is one year with every derived figure.
type Computed struct {
	Year  Year
	First bool

	GrossSales, NetSales                         Paise
	SalesGrowth                                  Cell
	OpenRM, OpenSIP, OpenFG                      Paise
	ManufSub, COP, COS, CostSub, OPBI            Paise
	Interest, OPAI, PBT, PAT, Retained           Paise
	Purchases                                    Paise
	OCL, TCL, TermLiab, TOL, NW, TotalLiab       Paise
	Inventory, Receivables, CAOtherAll, TCA      Paise
	NetBlock, NonCurrent, TotalAssets, Diff, TNW Paise
	NWC                                          Paise
	Hold                                         map[string]Cell

	WCG, MinNWC, Item6, Item7, MPBF, NWCShortfall, BankOverMPBF Paise
	TReq, TMargin, TMinShare, TBank, TShortfall, TReqLessNWC    Paise
	TBankCell                                                   Cell

	TNWForRatio      Paise
	CurrentRatio     Cell
	TOLTNW, TLTNW    Cell
	DSCR             Cell
	DSCRNum, DSCRDen Paise
}

func (c *Computed) v(key string) Paise { return c.Year.Values[key] }

// Flow is the change from one year to the next, as Form VI reads it.
type Flow struct {
	From, To string

	SrcProfit, SrcDep, SrcCapital, SrcTermLiab, SrcGross, SrcNonCurrent, SrcAccDep, Sources Paise
	UseLoss, UseTermLiab, UseGross, UseNonCurrent, UseDividend, UseCapital, UseAccDep, Uses Paise

	LTSurplus, DeltaCA, DeltaInventory, DeltaReceivables, DeltaCAOther Paise
	DeltaOCL, DeltaWCG, NetSurplus, DeltaBank, Unreconciled            Paise
}

// Check is one finding about the figures. Level "bad" makes every export a draft.
type Check struct {
	Level string `json:"level"` // bad, warn, info
	Year  string `json:"year,omitempty"`
	Text  string `json:"text"`
}

// Analysis is the whole file worked out.
type Analysis struct {
	Years       []*Computed
	Flows       []Flow
	Checks      []Check
	DraftReason []string
	AvgDSCR     Cell
}

func pos(p Paise) Paise {
	if p > 0 {
		return p
	}
	return 0
}

func neg(p Paise) Paise {
	if p < 0 {
		return -p
	}
	return 0
}

// Analyse works out every form for every year. It never fails: a figure
// that cannot be worked out is a cell saying why, and a problem with the
// figures is a Check.
func Analyse(f *File) Analysis {
	a := Analysis{}
	p := f.Params
	var prev *Computed
	for i := range f.Years {
		c := &Computed{Year: f.Years[i], First: i == 0, Hold: map[string]Cell{}}
		if c.Year.Values == nil {
			c.Year.Values = map[string]Paise{}
		}
		computeYear(c, prev, p)
		a.Years = append(a.Years, c)
		if prev != nil {
			a.Flows = append(a.Flows, flow(prev, c))
		}
		prev = c
	}
	a.AvgDSCR = averageDSCR(a.Years)
	a.Checks = checks(f, a)
	for _, ch := range a.Checks {
		if ch.Level == "bad" {
			reason := ch.Text
			if ch.Year != "" {
				reason = ch.Year + ": " + reason
			}
			a.DraftReason = append(a.DraftReason, reason)
		}
	}
	return a
}

func computeYear(c, prev *Computed, p Params) {
	v := c.v
	c.GrossSales = v("sales_dom") + v("sales_exp")
	c.NetSales = c.GrossSales - v("duties")
	switch {
	case prev == nil:
		c.SalesGrowth = NA("no earlier year")
	default:
		c.SalesGrowth = PctCell(NewRatio(c.NetSales-prev.NetSales, prev.NetSales), "no net sales the year before")
	}
	if prev == nil {
		c.OpenRM, c.OpenSIP, c.OpenFG = v("open_rm"), v("open_sip"), v("open_fg")
	} else {
		c.OpenRM, c.OpenSIP, c.OpenFG = prev.v("stock_rm"), prev.v("stock_sip"), prev.v("stock_fg")
	}
	c.ManufSub = v("rm") + v("spares") + v("power") + v("labour") + v("mfg_other") + v("dep")
	c.COP = c.ManufSub + c.OpenSIP - v("stock_sip")
	c.COS = c.COP + c.OpenFG - v("stock_fg")
	c.CostSub = c.COS + v("sga")
	c.OPBI = c.NetSales - c.CostSub
	c.Interest = v("int_wc") + v("int_tl")
	c.OPAI = c.OPBI - c.Interest
	c.PBT = c.OPAI + v("oth_inc") - v("oth_exp")
	c.PAT = c.PBT - v("tax")
	c.Retained = c.PAT - v("div")
	c.Purchases = v("rm") + v("stock_rm") - c.OpenRM

	c.OCL = v("st_other") + v("creditors") + v("adv_cust") + v("prov_tax") + v("div_pay") + v("statutory") + v("tl_current") + v("ocl_other")
	c.TCL = v("bank_wc") + c.OCL
	c.TermLiab = v("debentures") + v("pref") + v("tl") + v("dpc") + v("deposits") + v("promoter") + v("tl_other")
	c.TOL = c.TCL + c.TermLiab
	c.NW = v("capital") + v("gen_res") + v("reval") + v("oth_res") + v("pl_surplus")
	c.TotalLiab = c.TOL + c.NW

	c.Inventory = v("stock_rm") + v("stock_sip") + v("stock_fg") + v("stock_spares")
	c.Receivables = v("recv_dom") + v("recv_exp")
	c.CAOtherAll = v("cash") + v("inv_st") + v("def_recv_cur") + v("adv_tax") + v("ca_other")
	c.TCA = c.Inventory + c.Receivables + c.CAOtherAll + v("adv_supp")
	c.NetBlock = v("gross_block") - v("acc_dep")
	c.NonCurrent = v("inv_lt") + v("adv_capital") + v("def_recv") + v("debtors_6m") + v("nc_other")
	c.TotalAssets = c.TCA + c.NetBlock + c.NonCurrent + v("intangibles")
	c.Diff = c.TotalLiab - c.TotalAssets
	c.TNW = c.NW - v("intangibles")
	c.NWC = c.TCA - c.TCL

	m := c.Year.Months
	c.Hold["rm"] = monthsCell(v("stock_rm"), m, v("rm"), "raw materials consumed")
	c.Hold["spares"] = monthsCell(v("stock_spares"), m, v("spares"), "spares consumed")
	c.Hold["sip"] = monthsCell(v("stock_sip"), m, c.COP, "cost of production")
	c.Hold["fg"] = monthsCell(v("stock_fg"), m, c.COS, "cost of sales")
	c.Hold["recv_dom"] = monthsCell(v("recv_dom"), m, v("sales_dom"), "domestic sales")
	c.Hold["recv_exp"] = monthsCell(v("recv_exp"), m, v("sales_exp"), "export sales")
	c.Hold["creditors"] = monthsCell(v("creditors"), m, c.Purchases, "purchases")

	// Second method of lending.
	c.WCG = c.TCA - c.OCL
	marginBase := c.TCA
	if p.ExcludeExportRecv {
		marginBase -= v("recv_exp")
	}
	c.MinNWC = Percent(marginBase, p.TandonMarginBP)
	c.Item6 = c.WCG - c.MinNWC
	c.Item7 = c.WCG - c.NWC
	c.MPBF = pos(min(c.Item6, c.Item7))
	c.NWCShortfall = pos(c.MinNWC - c.NWC)
	c.BankOverMPBF = pos(v("bank_wc") - c.MPBF)

	// Turnover method.
	c.TReq = Percent(c.GrossSales, p.TurnoverReqBP)
	c.TMargin = Percent(c.GrossSales, p.TurnoverMarginBP)
	c.TMinShare = c.TReq - c.TMargin
	c.TShortfall = pos(c.TMargin - c.NWC)
	c.TReqLessNWC = pos(c.TReq - c.NWC)
	// RBI/2005-06/112 Annexure I (iv): NWC above the margin is reckoned, so the bank finances only the rest.
	c.TBank = min(c.TMinShare, c.TReqLessNWC)
	c.TBankCell = MoneyCell(c.TBank)
	if c.TBank > p.TurnoverCapPaise {
		c.TBankCell.Flag = "warn"
		c.TBankCell.Note = "above the Rs " + p.TurnoverCapPaise.Rupees() + " limit the RBI turnover method is written for"
	}

	// Ratios.
	c.CurrentRatio = benchmark(RatioCell(NewRatio(c.TCA, c.TCL), "no current liabilities"), NewRatio(c.TCA, c.TCL), p.MinCurrentRatio, true)
	tol, tl, tnw := c.TOL, c.TermLiab, c.TNW
	if p.PromoterAsQuasi {
		tol -= v("promoter")
		tl -= v("promoter")
		tnw += v("promoter")
	}
	c.TNWForRatio = tnw
	switch {
	case tnw == 0:
		c.TOLTNW, c.TLTNW = NA("tangible net worth is nil"), NA("tangible net worth is nil")
	case tnw < 0:
		why := "tangible net worth is negative (Rs " + tnw.Rupees() + "); outside liabilities exceed the owners' stake"
		c.TOLTNW, c.TLTNW = NA(why), NA(why)
		c.TOLTNW.Flag, c.TLTNW.Flag = "bad", "bad"
	default:
		c.TOLTNW = benchmark(RatioCell(NewRatio(tol, tnw), ""), NewRatio(tol, tnw), p.MaxTOLTNW, false)
		c.TLTNW = RatioCell(NewRatio(tl, tnw), "")
	}
	c.DSCRNum = c.PAT + v("dep") + v("int_tl")
	c.DSCRDen = v("tl_repay") + v("int_tl")
	c.DSCR = benchmark(RatioCell(NewRatio(c.DSCRNum, c.DSCRDen), "no term-loan principal or interest due this year"), NewRatio(c.DSCRNum, c.DSCRDen), p.MinDSCR, true)
}

// benchmark adds the operator's own benchmark to a ratio cell. With none set
// there is no verdict at all.
func benchmark(c Cell, r Ratio, raw string, atLeast bool) Cell {
	if c.Kind != "ratio" || raw == "" {
		return c
	}
	want, err := ParseHundredths(raw)
	if err != nil {
		return c
	}
	cmp := r.Cmp(want)
	switch {
	case atLeast && cmp >= 0, !atLeast && cmp <= 0:
		c.Flag, c.Note = "ok", "meets your benchmark of "+Hundredths(want)+" (set by you, from your bank's terms)"
	case atLeast:
		c.Flag, c.Note = "bad", "below your benchmark of "+Hundredths(want)+" (set by you, from your bank's terms)"
	default:
		c.Flag, c.Note = "bad", "above your ceiling of "+Hundredths(want)+" (set by you, from your bank's terms)"
	}
	return c
}

// averageDSCR is total accrual over total debt service across the estimated
// and projected years, the usual way a repayment period is averaged.
func averageDSCR(years []*Computed) Cell {
	var num, den Paise
	n := 0
	for _, y := range years {
		if y.Year.Kind == Estimated || y.Year.Kind == Projected {
			num += y.DSCRNum
			den += y.DSCRDen
			n++
		}
	}
	if n == 0 {
		return NA("no estimated or projected year")
	}
	return RatioCell(NewRatio(num, den), "no debt service due in the estimated and projected years")
}

func flow(a, b *Computed) Flow {
	f := Flow{From: a.Year.Label, To: b.Year.Label}
	f.SrcProfit, f.UseLoss = pos(b.PAT), neg(b.PAT)
	f.SrcDep = b.v("dep")
	capital := (b.NW - a.NW) - (b.PAT - b.v("div"))
	f.SrcCapital, f.UseCapital = pos(capital), neg(capital)
	dTL := b.TermLiab - a.TermLiab
	f.SrcTermLiab, f.UseTermLiab = pos(dTL), neg(dTL)
	dGross := b.v("gross_block") - a.v("gross_block")
	f.SrcGross, f.UseGross = neg(dGross), pos(dGross)
	dNC := (b.NonCurrent + b.v("intangibles")) - (a.NonCurrent + a.v("intangibles"))
	f.SrcNonCurrent, f.UseNonCurrent = neg(dNC), pos(dNC)
	accAdj := (b.v("acc_dep") - a.v("acc_dep")) - b.v("dep")
	f.SrcAccDep, f.UseAccDep = pos(accAdj), neg(accAdj)
	f.UseDividend = b.v("div")
	f.Sources = f.SrcProfit + f.SrcDep + f.SrcCapital + f.SrcTermLiab + f.SrcGross + f.SrcNonCurrent + f.SrcAccDep
	f.Uses = f.UseLoss + f.UseTermLiab + f.UseGross + f.UseNonCurrent + f.UseDividend + f.UseCapital + f.UseAccDep
	f.LTSurplus = f.Sources - f.Uses
	f.DeltaCA = b.TCA - a.TCA
	f.DeltaInventory = b.Inventory - a.Inventory
	f.DeltaReceivables = b.Receivables - a.Receivables
	f.DeltaCAOther = f.DeltaCA - f.DeltaInventory - f.DeltaReceivables
	f.DeltaOCL = b.OCL - a.OCL
	f.DeltaWCG = f.DeltaCA - f.DeltaOCL
	f.NetSurplus = f.LTSurplus - f.DeltaWCG
	f.DeltaBank = b.v("bank_wc") - a.v("bank_wc")
	f.Unreconciled = f.NetSurplus + f.DeltaBank
	return f
}

func checks(f *File, a Analysis) []Check {
	var out []Check
	if len(a.Years) == 0 {
		return []Check{{Level: "bad", Text: "no years entered yet"}}
	}
	if !f.Params.Confirmed() {
		out = append(out, Check{Level: "bad", Text: "the assessment parameters (margins, turnover shares, benchmarks) have not been confirmed against your bank's current norms"})
	}
	hasProjection := false
	seenForecast := ""
	for i, y := range a.Years {
		label := y.Year.Label
		if y.Diff != 0 {
			out = append(out, Check{Level: "bad", Year: label, Text: fmt.Sprintf("the balance sheet does not balance: total liabilities less total assets is Rs %s", y.Diff.Rupees())})
		}
		if y.v("acc_dep") > y.v("gross_block") {
			out = append(out, Check{Level: "warn", Year: label, Text: "accumulated depreciation is larger than the gross block, so the net block is negative"})
		}
		if y.Year.Months != 12 {
			out = append(out, Check{Level: "warn", Year: label, Text: fmt.Sprintf("a %d-month period: months held allow for it, but the turnover method and the ratios use the period's figures as they stand, not annualised", y.Year.Months)})
		}
		if y.COS < 0 {
			out = append(out, Check{Level: "warn", Year: label, Text: "cost of sales works out negative; check the stock figures"})
		}
		if y.Year.Kind == Estimated || y.Year.Kind == Projected {
			hasProjection = true
			if seenForecast == "" {
				seenForecast = label
			}
		} else if seenForecast != "" {
			out = append(out, Check{Level: "warn", Year: label, Text: "this " + KindLabel[y.Year.Kind] + " year comes after " + seenForecast + ", which is an estimate or projection; check the kinds and dates"})
		}
		if i == 0 {
			continue
		}
		p := a.Years[i-1]
		for _, key := range []string{"open_rm", "open_sip", "open_fg"} {
			typed, ok := y.Year.Values[key]
			if !ok {
				continue
			}
			used := map[string]Paise{"open_rm": y.OpenRM, "open_sip": y.OpenSIP, "open_fg": y.OpenFG}[key]
			if typed != used {
				out = append(out, Check{Level: "warn", Year: label, Text: fmt.Sprintf("%s typed as Rs %s is not used: this year takes %s's closing stock, Rs %s", inputByKey[key].Label, typed.Rupees(), p.Year.Label, used.Rupees())})
			}
		}
		if prevDue := p.v("tl_current"); prevDue != y.v("tl_repay") {
			out = append(out, Check{Level: "warn", Year: label, Text: fmt.Sprintf("term-loan principal repayable this year is Rs %s, but %s showed Rs %s of instalments due within one year; the DSCR uses Rs %s", y.v("tl_repay").Rupees(), p.Year.Label, prevDue.Rupees(), y.v("tl_repay").Rupees())})
		}
		pe, _ := time.Parse("2006-01-02", p.Year.End)
		ce, _ := time.Parse("2006-01-02", y.Year.End)
		expected := pe.AddDate(0, y.Year.Months, 0)
		if gap := ce.Sub(expected).Hours() / 24; gap > 7 || gap < -7 {
			out = append(out, Check{Level: "warn", Year: label, Text: fmt.Sprintf("a %d-month period ending %s does not start right after %s ended on %s; the fund flow compares them anyway", y.Year.Months, y.Year.End, p.Year.Label, p.Year.End)})
		}
	}
	if !hasProjection {
		out = append(out, Check{Level: "warn", Text: "no estimated or projected year: banks assess a limit on the figures for the year ahead"})
	}
	if len(a.Years) < 2 {
		out = append(out, Check{Level: "info", Text: "the fund flow needs at least two years"})
	}
	if f.Params.PromoterAsQuasi {
		out = append(out, Check{Level: "info", Text: "unsecured loans from promoters are counted as net worth in TOL/TNW, as you chose; this is a bank's choice, usually only when the loans are subordinated"})
	}
	return out
}
