package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/sreenivas-sadhu-prabhakara/cma-data-builder-bank-working-capital/internal/cma"
)

const maxBodyBytes = 1 << 20

// Server is the local interface and its JSON API over one Store. It is
// same-origin and makes no outbound request.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
	now   func() time.Time
}

// NewServer builds the router.
func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux(), now: time.Now}
	s.mux.Handle("GET /", http.FileServerFS(ui))
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/report", s.handleReport)
	s.mux.HandleFunc("GET /api/cma.xlsx", s.handleXLSX)
	s.mux.HandleFunc("GET /api/cma.pdf", s.handlePDF)
	s.mux.HandleFunc("PUT /api/business", s.handleBusiness)
	s.mux.HandleFunc("POST /api/year", s.handlePutYear)
	s.mux.HandleFunc("DELETE /api/year", s.handleDeleteYear)
	s.mux.HandleFunc("PUT /api/params", s.handleParams)
	s.mux.HandleFunc("POST /api/confirm", s.handleConfirm)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		// A page in another tab can post a plain form to this address, but it
		// cannot send JSON without a preflight this server never answers.
		if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
			writeError(w, http.StatusUnsupportedMediaType, errors.New("send JSON"))
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

type yearView struct {
	ID     string            `json:"id"`
	Label  string            `json:"label"`
	End    string            `json:"end"`
	Kind   string            `json:"kind"`
	Months int               `json:"months"`
	Values map[string]string `json:"values"`
}

type paramsView struct {
	TandonMargin    string `json:"tandonMargin"`
	ExcludeExport   bool   `json:"excludeExportReceivables"`
	TurnoverReq     string `json:"turnoverRequirement"`
	TurnoverMargin  string `json:"turnoverMargin"`
	TurnoverCap     string `json:"turnoverCap"`
	PromoterAsQuasi bool   `json:"promoterLoansAsQuasiEquity"`
	MinCurrentRatio string `json:"minCurrentRatio"`
	MinDSCR         string `json:"minDSCR"`
	MaxTOLTNW       string `json:"maxTOLTNW"`
}

func viewParams(p cma.Params) paramsView {
	return paramsView{
		TandonMargin: cma.Hundredths(int64(p.TandonMarginBP)), ExcludeExport: p.ExcludeExportRecv,
		TurnoverReq: cma.Hundredths(int64(p.TurnoverReqBP)), TurnoverMargin: cma.Hundredths(int64(p.TurnoverMarginBP)),
		TurnoverCap: p.TurnoverCapPaise.Rupees(), PromoterAsQuasi: p.PromoterAsQuasi,
		MinCurrentRatio: p.MinCurrentRatio, MinDSCR: p.MinDSCR, MaxTOLTNW: p.MaxTOLTNW,
	}
}

type kindOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	out := struct {
		DataFile    string       `json:"dataFile"`
		Business    string       `json:"business"`
		Years       []yearView   `json:"years"`
		Inputs      []cma.Input  `json:"inputs"`
		Kinds       []kindOption `json:"kinds"`
		Params      paramsView   `json:"params"`
		Defaults    paramsView   `json:"defaults"`
		Fingerprint string       `json:"fingerprint"`
		Confirmed   bool         `json:"confirmed"`
		ConfirmedAt string       `json:"confirmedAt"`
		MaxYears    int          `json:"maxYears"`
		Notice      string       `json:"notice"`
	}{DataFile: s.store.Path(), Years: []yearView{}, Inputs: cma.Inputs, MaxYears: cma.MaxYears, Notice: cma.LayoutNotice,
		Defaults: viewParams(cma.DefaultParams())}
	for _, k := range []string{cma.Audited, cma.Provisional, cma.Estimated, cma.Projected} {
		out.Kinds = append(out.Kinds, kindOption{Value: k, Label: cma.KindLabel[k]})
	}
	s.store.Read(func(f *cma.File) {
		out.Business = f.Business
		out.Params = viewParams(f.Params)
		out.Fingerprint = f.Params.Fingerprint()
		out.Confirmed = f.Params.Confirmed()
		out.ConfirmedAt = f.Params.ConfirmedAt
		for _, y := range f.Years {
			v := yearView{ID: y.ID, Label: y.Label, End: y.End, Kind: y.Kind, Months: y.Months, Values: map[string]string{}}
			for key, p := range y.Values {
				v.Values[key] = p.Rupees()
			}
			out.Years = append(out.Years, v)
		}
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) report() cma.Report {
	var r cma.Report
	s.store.Read(func(f *cma.File) { r = cma.BuildReport(f, s.now()) })
	return r
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.report())
}

// The download names carry no business name or year: a file name ends up in
// e-mail subjects and shared folders.
func (s *Server) handleXLSX(w http.ResponseWriter, r *http.Request) {
	raw, err := cma.Workbook(s.report())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="cma-data.xlsx"`)
	_, _ = w.Write(raw)
}

func (s *Server) handlePDF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="cma-data.pdf"`)
	_, _ = w.Write(cma.PDF(s.report()))
}

func (s *Server) handleBusiness(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Business string `json:"business"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	name := strings.TrimSpace(in.Business)
	if len(name) > 120 {
		writeError(w, http.StatusBadRequest, errors.New("the business name is longer than 120 characters"))
		return
	}
	if err := s.store.Write(func(f *cma.File) error { f.Business = name; return nil }); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"business": name})
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) handlePutYear(w http.ResponseWriter, r *http.Request) {
	var in cma.YearInput
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	y, err := cma.ParseYear(in)
	var fields cma.FieldErrors
	if errors.As(err, &fields) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "nothing was saved: fix the lines marked below", "fields": fields})
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var id string
	if err := s.store.Write(func(f *cma.File) error {
		if err := f.PutYear(y, newID); err != nil {
			return err
		}
		for _, saved := range f.Years {
			if saved.End == y.End {
				id = saved.ID
			}
		}
		return nil
	}); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

func (s *Server) handleDeleteYear(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if err := s.store.Write(func(f *cma.File) error { return f.DeleteYear(id) }); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

func percentBP(name, raw string) (int, error) {
	v, err := cma.ParseHundredths(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	if v > 10_000 {
		return 0, fmt.Errorf("%s: %s%% is more than 100%%", name, raw)
	}
	return int(v), nil
}

func (s *Server) handleParams(w http.ResponseWriter, r *http.Request) {
	var in paramsView
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var p cma.Params
	var err error
	if p.TandonMarginBP, err = percentBP("second-method margin", in.TandonMargin); err == nil {
		if p.TurnoverReqBP, err = percentBP("turnover requirement", in.TurnoverReq); err == nil {
			p.TurnoverMarginBP, err = percentBP("turnover-method margin", in.TurnoverMargin)
		}
	}
	if err == nil {
		p.TurnoverCapPaise, err = cma.ParseRupees(in.TurnoverCap, false)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	p.ExcludeExportRecv, p.PromoterAsQuasi = in.ExcludeExport, in.PromoterAsQuasi
	p.MinCurrentRatio, p.MinDSCR, p.MaxTOLTNW = strings.TrimSpace(in.MinCurrentRatio), strings.TrimSpace(in.MinDSCR), strings.TrimSpace(in.MaxTOLTNW)
	if err := p.Check(); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(f *cma.File) error {
		// The old confirmation is kept; it only counts while the set is unchanged.
		p.ConfirmedFingerprint, p.ConfirmedAt = f.Params.ConfirmedFingerprint, f.Params.ConfirmedAt
		f.Params = p
		return nil
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"fingerprint": p.Fingerprint(), "confirmed": p.Confirmed()})
}

func (s *Server) handleConfirm(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Fingerprint string `json:"fingerprint"`
	}
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.store.Write(func(f *cma.File) error { return f.Params.Confirm(in.Fingerprint, s.now()) }); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"confirmed": true})
}

func decodeBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
