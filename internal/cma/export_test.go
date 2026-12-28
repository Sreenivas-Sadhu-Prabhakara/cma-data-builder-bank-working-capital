package cma

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"
)

func unzip(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	out := map[string]string{}
	for _, f := range z.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(body)
		dec := xml.NewDecoder(bytes.NewReader(body))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s is not well-formed XML: %v", f.Name, err)
			}
		}
	}
	return out
}

func TestWorkbook(t *testing.T) {
	f := fileWith(example())
	f.Business = `Made-up & "Sons" <Pvt>`
	raw, err := Workbook(BuildReport(f, time.Now()))
	if err != nil {
		t.Fatal(err)
	}
	parts := unzip(t, raw)
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml"} {
		if _, ok := parts[name]; !ok {
			t.Fatalf("missing %s", name)
		}
	}
	if n := strings.Count(parts["xl/workbook.xml"], "<sheet "); n != 1+len(formTitles) {
		t.Fatalf("%d sheets", n)
	}
	for _, name := range []string{"Notes", "Form II", "Form III", "Form IV", "Form V a", "Form V b", "Form VI", "Ratios"} {
		if !strings.Contains(parts["xl/workbook.xml"], `name="`+name+`"`) {
			t.Errorf("no sheet %q", name)
		}
	}
	notes := parts["xl/worksheets/sheet1.xml"]
	if !strings.Contains(notes, "DRAFT") || !strings.Contains(notes, "not been confirmed") || !strings.Contains(notes, "working layout") {
		t.Error("the notes sheet does not say it is a draft, and why, and whose layout it is")
	}
	if !strings.Contains(notes, "Made-up &amp; &#34;Sons&#34; &lt;Pvt&gt;") {
		t.Error("the business name is not escaped")
	}
	tandon := parts["xl/worksheets/sheet5.xml"]
	if !strings.Contains(tandon, "DRAFT - Form V (a)") || !strings.Contains(tandon, "<v>3500000.00</v>") {
		t.Error("the second-method sheet lacks its DRAFT title or the MPBF as a number")
	}

	// Confirmed and balanced: no DRAFT anywhere.
	f.Params.Confirm(f.Params.Fingerprint(), time.Now())
	raw, _ = Workbook(BuildReport(f, time.Now()))
	for name, body := range unzip(t, raw) {
		if strings.Contains(body, "DRAFT -") || strings.Contains(body, "DRAFT:") {
			t.Errorf("%s says DRAFT on a finished file", name)
		}
	}
}

func TestPDF(t *testing.T) {
	f := fileWith(example())
	raw := PDF(BuildReport(f, time.Now()))
	if !bytes.HasPrefix(raw, []byte("%PDF-1.4")) || !bytes.HasSuffix(raw, []byte("%%EOF\n")) {
		t.Fatal("not a PDF")
	}
	for _, want := range []string{"DRAFT - NOT READY TO SUBMIT", "(35,00,000.00) Tj", "Form V \\(a\\)", "working layout", "(3.79) Tj"} {
		if !bytes.Contains(raw, []byte(want)) {
			t.Errorf("PDF lacks %q", want)
		}
	}
	// Eight years still render, and an undefined ratio prints a footnote, not a number.
	var years []Year
	for i := 0; i < MaxYears; i++ {
		y := next(example(), "FY 20"+string(rune('2'+i/10))+string(rune('0'+i%10)), "20"+string(rune('2'+i/10))+string(rune('0'+i%10))+"-03-31", Projected)
		delete(y.Values, "tl_repay")
		delete(y.Values, "int_tl")
		years = append(years, y)
	}
	raw = PDF(BuildReport(fileWith(years...), time.Now()))
	if !bytes.Contains(raw, []byte("n.d.")) || !bytes.Contains(raw, []byte("no term-loan principal or interest due this year")) {
		t.Error("an undefined DSCR is not footnoted")
	}
}
