package cma

import (
	"fmt"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/cma-data-builder-bank-working-capital/internal/pdf"
)

const (
	pdfMargin = 30.0
	pdfColW   = 80.0
	pdfSize   = 7.0
	pdfLead   = 9.0
	pdfBottom = pdf.PageH - 34
)

type pdfWriter struct {
	d    *pdf.Doc
	y    float64
	page int
	r    Report
}

func (w *pdfWriter) header() {
	w.page++
	left := "CMA data: " + w.r.Business
	if w.r.Draft {
		left = "DRAFT - NOT READY TO SUBMIT - " + left
	}
	w.d.Text(pdfMargin, 22, 8, pdf.HelveticaBold, left)
	w.d.TextRight(pdf.PageW-pdfMargin, 22, 7, pdf.Helvetica, fmt.Sprintf("Prepared %s - page %d", w.r.Generated, w.page))
	w.d.Line(pdfMargin, 27, pdf.PageW-pdfMargin, 27, 0.4)
	w.d.Text(pdfMargin, pdf.PageH-18, 6, pdf.Helvetica, "Open MSME CMA Data Builder. "+w.r.Notice)
	w.y = 42
}

func (w *pdfWriter) need(h float64) {
	if w.y+h > pdfBottom {
		w.d.AddPage()
		w.header()
	}
}

func (w *pdfWriter) para(size float64, f pdf.Font, text string, width float64) {
	for _, line := range pdf.Wrap(f, size, width, text) {
		w.need(size + 3)
		w.d.Text(pdfMargin, w.y, size, f, line)
		w.y += size + 3
	}
}

// fitRight writes s right-aligned at x, shrinking it to fit the column.
func (w *pdfWriter) fitRight(x, y float64, f pdf.Font, s string) {
	size := pdfSize
	for size > 4.5 && pdf.Width(f, size, s) > pdfColW-6 {
		size -= 0.5
	}
	w.d.TextRight(x, y, size, f, s)
}

func (w *pdfWriter) table(t Table) {
	full := pdf.PageW - 2*pdfMargin
	w.need(60)
	w.y += 6
	w.para(10, pdf.HelveticaBold, t.Title, full)
	w.para(6.5, pdf.Helvetica, t.Note+" "+Units, full)
	labelW := full - pdfColW*float64(len(t.Columns))
	if t.Empty != "" {
		w.para(pdfSize, pdf.Helvetica, t.Empty, full)
		return
	}
	heads := func() {
		w.need(24)
		for i, c := range t.Columns {
			x := pdfMargin + labelW + pdfColW*float64(i+1)
			w.fitRight(x, w.y, pdf.HelveticaBold, c.Label)
			w.fitRight(x, w.y+8, pdf.Helvetica, c.Sub)
		}
		w.y += 12
		w.d.Line(pdfMargin, w.y, pdf.PageW-pdfMargin, w.y, 0.4)
		w.y += pdfLead
	}
	heads()
	var notes []string
	noteNo := map[string]int{}
	for _, rw := range t.Rows {
		font := pdf.Helvetica
		if rw.Style != Line {
			font = pdf.HelveticaBold
		}
		lines := pdf.Wrap(font, pdfSize, labelW-8, rw.Label)
		if len(lines) == 0 {
			lines = []string{""}
		}
		if w.y+pdfLead*float64(len(lines)) > pdfBottom {
			w.d.AddPage()
			w.header()
			heads()
		}
		for i, l := range lines {
			indent := float64(len(rw.Label)-len(strings.TrimLeft(rw.Label, " "))) * 2
			if i > 0 {
				indent += 6
			}
			w.d.Text(pdfMargin+indent, w.y+pdfLead*float64(i), pdfSize, font, strings.TrimSpace(l))
		}
		for i, c := range rw.Cells {
			x := pdfMargin + labelW + pdfColW*float64(i+1)
			text := c.Text
			if c.Kind == "na" {
				text = "n.d."
			}
			reason := c.Note
			if c.Kind == "na" {
				reason = c.Text
			}
			if reason != "" {
				n, ok := noteNo[reason]
				if !ok {
					notes = append(notes, reason)
					n = len(notes)
					noteNo[reason] = n
				}
				text = fmt.Sprintf("[%d] %s", n, text)
			}
			if c.Flag == "bad" {
				text = "!! " + text
			}
			w.fitRight(x, w.y, pdf.Courier, text)
		}
		w.y += pdfLead * float64(len(lines))
		if rw.Style == Total {
			w.d.Line(pdfMargin, w.y-pdfLead+2, pdf.PageW-pdfMargin, w.y-pdfLead+2, 0.2)
		}
	}
	for i, n := range notes {
		w.para(6.5, pdf.Helvetica, fmt.Sprintf("[%d] %s", i+1, n), full)
	}
	w.y += 4
}

// PDF writes the report as a landscape A4 document.
func PDF(r Report) []byte {
	w := &pdfWriter{d: pdf.New(), r: r}
	w.header()
	full := pdf.PageW - 2*pdfMargin
	w.para(14, pdf.HelveticaBold, "CMA data: "+r.Business, full)
	if r.Draft {
		w.para(11, pdf.HelveticaBold, "DRAFT - not ready to submit, because:", full)
		for _, reason := range r.DraftReasons {
			w.para(8, pdf.Helvetica, "- "+reason, full)
		}
	} else {
		w.para(8, pdf.Helvetica, "Every balance sheet balances and the parameters below were confirmed by the preparer on "+r.ConfirmedAt+".", full)
	}
	w.y += 4
	w.para(7, pdf.Helvetica, r.Notice, full)
	w.para(7, pdf.Helvetica, r.Units, full)
	if len(r.Checks) > 0 {
		w.y += 4
		w.para(9, pdf.HelveticaBold, "Checks on the figures", full)
		for _, c := range r.Checks {
			text := strings.ToUpper(c.Level) + ": " + c.Text
			if c.Year != "" {
				text = strings.ToUpper(c.Level) + " (" + c.Year + "): " + c.Text
			}
			w.para(7, pdf.Helvetica, text, full)
		}
	}
	w.y += 4
	w.para(9, pdf.HelveticaBold, "Assessment parameters", full)
	for _, p := range r.Params {
		w.para(7, pdf.Helvetica, p.Label+": "+p.Value+". "+p.Source, full)
	}
	for _, t := range r.Tables {
		w.d.AddPage()
		w.header()
		w.table(t)
	}
	return w.d.Bytes()
}
