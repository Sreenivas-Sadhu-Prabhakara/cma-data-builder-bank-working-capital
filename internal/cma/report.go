package cma

import "time"

// Column heads one year (or, in the fund flow, one change between years).
type Column struct {
	Label string `json:"label"`
	Sub   string `json:"sub"`
}

// Row is one line of a finished table.
type Row struct {
	Label string `json:"label"`
	Style string `json:"style"`
	Cells []Cell `json:"cells"`
}

// Table is one finished form.
type Table struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Note    string   `json:"note"`
	Columns []Column `json:"columns"`
	Rows    []Row    `json:"rows"`
	Empty   string   `json:"empty,omitempty"`
}

// ParamLine is one assessment parameter with where it comes from.
type ParamLine struct {
	Label  string `json:"label"`
	Value  string `json:"value"`
	Source string `json:"source"`
}

// Report is everything a screen or an export shows.
type Report struct {
	Business     string      `json:"business"`
	Generated    string      `json:"generated"`
	Notice       string      `json:"notice"`
	Units        string      `json:"units"`
	Draft        bool        `json:"draft"`
	DraftReasons []string    `json:"draftReasons"`
	Checks       []Check     `json:"checks"`
	Tables       []Table     `json:"tables"`
	Params       []ParamLine `json:"params"`
	Fingerprint  string      `json:"fingerprint"`
	Confirmed    bool        `json:"confirmed"`
	ConfirmedAt  string      `json:"confirmedAt,omitempty"`
}

// Units is said on every table, so a figure in rupees is never read as lakh.
const Units = "All amounts in rupees (Rs), to the paisa. Ratios to two decimals and percentages rounded half away from zero; amounts are exact."

// Sources for the parameters, printed beside each one.
const (
	srcTurnover = "RBI FAQ on MSME lending (updated 29 Jul 2025): minimum 20% of estimated turnover, limits up to Rs 5 crore; RBI Master Circular on Management of Advances to UCBs (11 Aug 2005): 25% requirement, 5% borrower margin. Your bank decides."
	srcTandon   = "Tandon Working Group second method, as commonly described. Not verified in an opened RBI text; RBI withdrew the MPBF prescription (Master Circular, 11 Aug 2005, para 3.1.2). Check with your bank."
	srcBank     = "Set by you from your bank's sanction terms; no regulatory figure."
)

// BuildReport lays every form out from an analysis.
func BuildReport(f *File, now time.Time) Report {
	a := Analyse(f)
	r := Report{
		Business:     f.Business,
		Generated:    now.Format("2 Jan 2006 15:04"),
		Notice:       LayoutNotice,
		Units:        Units,
		DraftReasons: a.DraftReason,
		Draft:        len(a.DraftReason) > 0,
		Checks:       a.Checks,
		Fingerprint:  f.Params.Fingerprint(),
		Confirmed:    f.Params.Confirmed(),
		ConfirmedAt:  f.Params.ConfirmedAt,
		Params:       paramLines(f.Params),
	}
	if r.DraftReasons == nil {
		r.DraftReasons = []string{}
	}
	if r.Checks == nil {
		r.Checks = []Check{}
	}
	cols := make([]Column, len(a.Years))
	for i, y := range a.Years {
		cols[i] = Column{Label: y.Year.Label, Sub: KindLabel[y.Year.Kind] + " · " + y.Year.End}
	}
	tables := map[string][]row{"operating": operatingRows, "balance": balanceRows, "current": currentRows, "tandon": tandonRows, "turnover": turnoverRows, "ratios": ratioRows}
	for _, t := range formTitles {
		table := Table{ID: t.ID, Title: t.Title, Note: t.Note, Columns: cols, Rows: []Row{}}
		if t.ID == "flow" {
			table = flowTable(t.ID, t.Title, t.Note, a.Flows)
		} else {
			for _, rw := range tables[t.ID] {
				out := Row{Label: rw.label, Style: rw.style, Cells: []Cell{}}
				for _, y := range a.Years {
					if rw.cell == nil {
						out.Cells = append(out.Cells, Cell{Kind: "blank"})
					} else {
						out.Cells = append(out.Cells, rw.cell(y))
					}
				}
				table.Rows = append(table.Rows, out)
			}
			if t.ID == "ratios" {
				avg := Row{Label: "Average DSCR over the estimated and projected years (total accrual / total debt service)", Style: Total, Cells: []Cell{}}
				for i := range a.Years {
					if i == len(a.Years)-1 {
						avg.Cells = append(avg.Cells, a.AvgDSCR)
					} else {
						avg.Cells = append(avg.Cells, Cell{Kind: "blank"})
					}
				}
				table.Rows = append(table.Rows, avg)
			}
		}
		if len(a.Years) == 0 {
			table.Empty = "No years entered yet. Add a year under Years and figures."
		}
		r.Tables = append(r.Tables, table)
	}
	return r
}

func flowTable(id, title, note string, flows []Flow) Table {
	t := Table{ID: id, Title: title, Note: note, Columns: []Column{}, Rows: []Row{}}
	for _, f := range flows {
		t.Columns = append(t.Columns, Column{Label: f.To, Sub: "change from " + f.From})
	}
	for _, fr := range flowRows {
		out := Row{Label: fr.label, Style: fr.style, Cells: []Cell{}}
		for i := range flows {
			if fr.get == nil {
				out.Cells = append(out.Cells, Cell{Kind: "blank"})
				continue
			}
			c := MoneyCell(fr.get(&flows[i]))
			if fr.label[0] == '9' && flows[i].Unreconciled != 0 {
				c.Flag, c.Note = "bad", "does not reconcile because a balance sheet does not balance"
			}
			out.Cells = append(out.Cells, c)
		}
		t.Rows = append(t.Rows, out)
	}
	if len(flows) == 0 {
		t.Empty = "The fund flow compares a year with the one before it, so it needs at least two years."
	}
	return t
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func orNone(s string) string {
	if s == "" {
		return "none set (no verdict shown)"
	}
	return s
}

func paramLines(p Params) []ParamLine {
	return []ParamLine{
		{"Second method: borrower's margin on current assets", Hundredths(int64(p.TandonMarginBP)) + "%", srcTandon},
		{"Second method: leave export receivables out of the margin base", yesNo(p.ExcludeExportRecv), srcTandon},
		{"Turnover method: working-capital requirement", Hundredths(int64(p.TurnoverReqBP)) + "% of turnover", srcTurnover},
		{"Turnover method: borrower's margin", Hundredths(int64(p.TurnoverMarginBP)) + "% of turnover", srcTurnover},
		{"Turnover method: limit it is written for", "Rs " + p.TurnoverCapPaise.Rupees(), srcTurnover},
		{"Count promoters' unsecured loans as net worth in TOL/TNW", yesNo(p.PromoterAsQuasi), srcBank},
		{"Benchmark: minimum current ratio", orNone(p.MinCurrentRatio), srcBank},
		{"Benchmark: minimum DSCR", orNone(p.MinDSCR), srcBank},
		{"Benchmark: maximum TOL/TNW", orNone(p.MaxTOLTNW), srcBank},
	}
}
