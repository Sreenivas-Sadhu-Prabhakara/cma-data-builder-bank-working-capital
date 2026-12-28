package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestServer(t *testing.T, path string) *Server {
	t.Helper()
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	ui, _ := fs.Sub(webFiles, "web")
	return NewServer(store, ui)
}

func call(t *testing.T, s *Server, method, path string, body any) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

var goodYear = map[string]any{
	"label": "FY 2026-27", "end": "2027-03-31", "kind": "projected", "months": 12,
	"values": map[string]string{"sales_dom": "1,80,00,000", "cash": "100,000", "capital": "1,00,000"},
}

func TestSaveYearAndSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cma-data.json")
	s := newTestServer(t, path)
	rec, out := call(t, s, "POST", "/api/year", goodYear)
	if rec.Code != 200 || out["id"] == "" {
		t.Fatalf("save: %d %v", rec.Code, out)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("data file: %v %v", info, err)
	}
	s = newTestServer(t, path) // a restart
	_, state := call(t, s, "GET", "/api/state", nil)
	years := state["years"].([]any)
	values := years[0].(map[string]any)["values"].(map[string]any)
	if len(years) != 1 || values["sales_dom"] != "1,80,00,000.00" || values["cash"] != "1,00,000.00" {
		t.Fatalf("after restart: %v", years)
	}
}

func TestBadLinesSaveNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cma-data.json")
	s := newTestServer(t, path)
	bad := map[string]any{"label": "FY 2026-27", "end": "2027-03-31", "kind": "projected", "months": 12,
		"values": map[string]string{"sales_dom": "1,80,00,000", "cash": "1,5", "creditors": "80,50"}}
	rec, out := call(t, s, "POST", "/api/year", bad)
	if rec.Code != 400 || len(out["fields"].([]any)) != 2 {
		t.Fatalf("want two field errors: %d %v", rec.Code, out)
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("a refused year still wrote the data file")
	}
	bad["kind"] = "Projected"
	bad["values"] = map[string]string{}
	if rec, _ := call(t, s, "POST", "/api/year", bad); rec.Code != 400 {
		t.Fatal("an option's label text was accepted as a kind")
	}
	_, state := call(t, s, "GET", "/api/state", nil)
	if len(state["years"].([]any)) != 0 {
		t.Fatal("memory changed although nothing was saved")
	}
}

func TestConfirmationAndDraftExports(t *testing.T) {
	s := newTestServer(t, filepath.Join(t.TempDir(), "cma-data.json"))
	call(t, s, "POST", "/api/year", goodYear) // balances: 1 L cash against 1 L capital
	call(t, s, "PUT", "/api/business", map[string]string{"business": "Secret Traders"})
	_, state := call(t, s, "GET", "/api/state", nil)
	stale := state["fingerprint"].(string)
	params := state["params"].(map[string]any)
	params["minDSCR"] = "1.25"
	if rec, _ := call(t, s, "PUT", "/api/params", params); rec.Code != 200 {
		t.Fatal("params not saved")
	}
	if rec, _ := call(t, s, "POST", "/api/confirm", map[string]string{"fingerprint": stale}); rec.Code != http.StatusConflict {
		t.Fatalf("a stale screen confirmed: %d", rec.Code)
	}
	_, rep := call(t, s, "GET", "/api/report", nil)
	if rep["draft"] != true {
		t.Fatal("unconfirmed parameters are not a draft")
	}
	_, state = call(t, s, "GET", "/api/state", nil)
	if rec, _ := call(t, s, "POST", "/api/confirm", map[string]string{"fingerprint": state["fingerprint"].(string)}); rec.Code != 200 {
		t.Fatal("could not confirm the current set")
	}
	_, rep = call(t, s, "GET", "/api/report", nil)
	if rep["draft"] != false {
		t.Fatalf("balanced and confirmed is still a draft: %v", rep["draftReasons"])
	}
	params["tandonMargin"] = "20"
	call(t, s, "PUT", "/api/params", params)
	_, rep = call(t, s, "GET", "/api/report", nil)
	if rep["draft"] != true {
		t.Fatal("changing a parameter did not clear the confirmation")
	}
	for _, p := range []string{"/api/cma.xlsx", "/api/cma.pdf"} {
		rec, _ := call(t, s, "GET", p, nil)
		cd := rec.Header().Get("Content-Disposition")
		if rec.Code != 200 || strings.Contains(cd, "Secret") || !strings.Contains(cd, "cma-data.") {
			t.Errorf("%s: %d %q", p, rec.Code, cd)
		}
	}
}

func TestRefusesFormPostsAndBadParams(t *testing.T) {
	s := newTestServer(t, filepath.Join(t.TempDir(), "cma-data.json"))
	req := httptest.NewRequest("POST", "/api/year", strings.NewReader(`{"label":"x"}`))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("a plain-text post from another page was accepted: %d", rec.Code)
	}
	_, state := call(t, s, "GET", "/api/state", nil)
	params := state["params"].(map[string]any)
	for field, bad := range map[string]string{"tandonMargin": "125", "turnoverMargin": "30", "turnoverCap": "5,00,00,00", "minDSCR": "1,25"} {
		p := map[string]any{}
		for k, v := range params {
			p[k] = v
		}
		p[field] = bad
		if rec, _ := call(t, s, "PUT", "/api/params", p); rec.Code != 400 {
			t.Errorf("%s = %q was accepted", field, bad)
		}
	}
}

func TestDamagedFilesAreRefused(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"empty":  "",
		"cut":    `{"amountsIn":"paise","years":[{"id":"a","label":"FY`,
		"rupees": `{"amountsIn":"rupees","years":[]}`,
		"line":   `{"amountsIn":"paise","years":[{"id":"a","label":"FY","end":"2026-03-31","kind":"audited","months":12,"values":{"made_up":5}}]}`,
	}
	for name, body := range cases {
		path := filepath.Join(dir, name+".json")
		_ = os.WriteFile(path, []byte(body), 0o600)
		if _, err := OpenStore(path); err == nil {
			t.Errorf("%s file opened", name)
		}
	}
}

// Review: straight after a save the form stays on the saved year, so a user
// typing the next year's label, date and figures replaced the earlier year
// with only "saved" to show for it. The served page must ask first when an
// edit changes a year's label or date. (Walked through in Chromium at 390px.)
func TestFormAsksBeforeAnEditReplacesAYear(t *testing.T) {
	s := newTestServer(t, filepath.Join(t.TempDir(), "d.json"))
	rec, _ := call(t, s, "GET", "/assets/app.js", nil)
	js := rec.Body.String()
	for _, want := range []string{"was.label !== body.label.trim() || was.end !== body.end", "window.confirm(\"This form is editing ", "figures will be gone"} {
		if !strings.Contains(js, want) {
			t.Errorf("the served app.js has no guard against replacing a year: missing %q", want)
		}
	}
}
