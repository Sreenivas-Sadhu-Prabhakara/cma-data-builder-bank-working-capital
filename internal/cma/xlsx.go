package cma

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// A minimal Office Open XML workbook: one sheet of notes and one per form,
// inline strings, numbers as numbers. Nothing outside archive/zip.

type xcell struct {
	text string
	num  string // when set, written as a number
	bold bool
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func colName(i int) string {
	name := ""
	for i++; i > 0; i = (i - 1) / 26 {
		name = string(rune('A'+(i-1)%26)) + name
	}
	return name
}

func sheetXML(rows [][]xcell, firstWidth int, cols int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><cols>`)
	fmt.Fprintf(&b, `<col min="1" max="1" width="%d" customWidth="1"/>`, firstWidth)
	if cols > 1 {
		fmt.Fprintf(&b, `<col min="2" max="%d" width="20" customWidth="1"/>`, cols)
	}
	b.WriteString(`</cols><sheetData>`)
	for r, cells := range rows {
		fmt.Fprintf(&b, `<row r="%d">`, r+1)
		for c, cell := range cells {
			ref := fmt.Sprintf("%s%d", colName(c), r+1)
			style := 0
			if cell.bold {
				style = 1
			}
			switch {
			case cell.num != "":
				fmt.Fprintf(&b, `<c r="%s" s="%d"><v>%s</v></c>`, ref, style+2, cell.num)
			case cell.text != "":
				fmt.Fprintf(&b, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, style, xmlEscape(cell.text))
			}
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String()
}

func sheetName(title string) string {
	name, _, _ := strings.Cut(title, ":")
	if title == "Key ratios" {
		name = "Ratios"
	}
	name = strings.NewReplacer("(", "", ")", "", "/", "-", "\\", "-", "?", "", "*", "", "[", "", "]", "").Replace(name)
	if len(name) > 31 {
		name = name[:31]
	}
	return strings.TrimSpace(name)
}

func notesRows(r Report) [][]xcell {
	rows := [][]xcell{
		{{text: "CMA data: " + r.Business, bold: true}},
		{{text: "Prepared with the CMA Data Builder (Open MSME) on " + r.Generated}},
	}
	if r.Draft {
		rows = append(rows, []xcell{{text: "DRAFT: not ready to submit, because:", bold: true}})
		for _, reason := range r.DraftReasons {
			rows = append(rows, []xcell{{text: "  - " + reason}})
		}
	} else {
		rows = append(rows, []xcell{{text: "Every balance sheet balances and the parameters were confirmed by the preparer on " + r.ConfirmedAt + "."}})
	}
	rows = append(rows, []xcell{}, []xcell{{text: r.Notice}}, []xcell{{text: r.Units}}, []xcell{})
	if len(r.Checks) > 0 {
		rows = append(rows, []xcell{{text: "Checks on the figures", bold: true}})
		for _, c := range r.Checks {
			text := strings.ToUpper(c.Level) + ": " + c.Text
			if c.Year != "" {
				text = strings.ToUpper(c.Level) + " (" + c.Year + "): " + c.Text
			}
			rows = append(rows, []xcell{{text: text}})
		}
		rows = append(rows, []xcell{})
	}
	rows = append(rows, []xcell{{text: "Assessment parameters", bold: true}, {text: "Value", bold: true}, {text: "Where it comes from", bold: true}})
	for _, p := range r.Params {
		rows = append(rows, []xcell{{text: p.Label}, {text: p.Value}, {text: p.Source}})
	}
	return rows
}

func tableRows(t Table, draft bool) [][]xcell {
	title := t.Title
	if draft {
		title = "DRAFT - " + title
	}
	rows := [][]xcell{{{text: title, bold: true}}, {{text: t.Note}}, {{text: Units}}, {}}
	header := []xcell{{text: "", bold: true}}
	sub := []xcell{{text: ""}}
	for _, c := range t.Columns {
		header = append(header, xcell{text: c.Label, bold: true})
		sub = append(sub, xcell{text: c.Sub})
	}
	rows = append(rows, header, sub)
	if t.Empty != "" {
		return append(rows, []xcell{{text: t.Empty}})
	}
	for _, rw := range t.Rows {
		bold := rw.Style != Line
		cells := []xcell{{text: rw.Label, bold: bold}}
		for _, c := range rw.Cells {
			switch {
			case c.Num != "" && c.Kind != "na":
				cells = append(cells, xcell{num: c.Num, bold: bold})
			default:
				cells = append(cells, xcell{text: c.Text})
			}
		}
		rows = append(rows, cells)
	}
	return rows
}

const stylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="4"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/><xf numFmtId="4" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/><xf numFmtId="4" fontId="1" fillId="0" borderId="0" xfId="0" applyNumberFormat="1" applyFont="1"/></cellXfs></styleSheet>`

// Workbook writes the report as an .xlsx file.
func Workbook(r Report) ([]byte, error) {
	type sheet struct {
		name string
		xml  string
	}
	sheets := []sheet{{"Notes", sheetXML(notesRows(r), 90, 3)}}
	for _, t := range r.Tables {
		sheets = append(sheets, sheet{sheetName(t.Title), sheetXML(tableRows(t, r.Draft), 70, len(t.Columns)+1)})
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	put := func(name, body string) error {
		w, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(body))
		return err
	}
	var ct, wbSheets, rels strings.Builder
	for i, s := range sheets {
		fmt.Fprintf(&ct, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
		fmt.Fprintf(&wbSheets, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlEscape(s.name), i+1, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
	}
	fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, len(sheets)+1)
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` + ct.String() + `</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + wbSheets.String() + `</sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + `</Relationships>`},
		{"xl/styles.xml", stylesXML},
	}
	for _, p := range parts {
		if err := put(p.name, p.body); err != nil {
			return nil, err
		}
	}
	for i, s := range sheets {
		if err := put(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), s.xml); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
