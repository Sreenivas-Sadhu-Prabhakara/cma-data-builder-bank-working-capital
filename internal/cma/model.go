package cma

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Kinds of year. A bank reads audited and projected figures very differently,
// so every column carries one and every export prints it.
const (
	Audited     = "audited"
	Provisional = "provisional"
	Estimated   = "estimated"
	Projected   = "projected"
)

// KindLabel is the column heading word for a kind.
var KindLabel = map[string]string{
	Audited:     "Audited",
	Provisional: "Provisional",
	Estimated:   "Estimated",
	Projected:   "Projected",
}

// MaxYears is the most columns one file holds: three past years, the current
// estimate and up to four projected years fit on one landscape page.
const MaxYears = 8

// File is everything the tool keeps: one business, its years and the
// assessment parameters. Amounts are integer paise, said in AmountsIn.
type File struct {
	AmountsIn string `json:"amountsIn"`
	Business  string `json:"business"`
	Years     []Year `json:"years"`
	Params    Params `json:"params"`
}

// Year is one column of the CMA data.
type Year struct {
	ID     string           `json:"id"`
	Label  string           `json:"label"`
	End    string           `json:"end"` // YYYY-MM-DD, the balance-sheet date
	Kind   string           `json:"kind"`
	Months int              `json:"months"`
	Values map[string]Paise `json:"values"`
}

// Params are the figures the bank, not the law, decides. None of them is
// presented as settled: the file is a draft until the operator confirms the
// exact set in use, and any change clears that confirmation.
type Params struct {
	TandonMarginBP       int    `json:"tandonMarginBP"`
	ExcludeExportRecv    bool   `json:"excludeExportReceivables"`
	TurnoverReqBP        int    `json:"turnoverRequirementBP"`
	TurnoverMarginBP     int    `json:"turnoverMarginBP"`
	TurnoverCapPaise     Paise  `json:"turnoverCapPaise"`
	PromoterAsQuasi      bool   `json:"promoterLoansAsQuasiEquity"`
	MinCurrentRatio      string `json:"minCurrentRatio"`
	MinDSCR              string `json:"minDSCR"`
	MaxTOLTNW            string `json:"maxTOLTNW"`
	ConfirmedFingerprint string `json:"confirmedFingerprint,omitempty"`
	ConfirmedAt          string `json:"confirmedAt,omitempty"`
}

// DefaultParams are the commonly described figures, each sourced or labelled
// in the README and on the parameters screen. Benchmarks start blank: a bank's
// sanction norm is the bank's, and this tool does not guess it.
func DefaultParams() Params {
	return Params{
		TandonMarginBP:    2500,
		ExcludeExportRecv: true,
		TurnoverReqBP:     2500,
		TurnoverMarginBP:  500,
		TurnoverCapPaise:  5_00_00_000 * 100, // Rs 5 crore
	}
}

// New is an empty file.
func New() *File {
	return &File{AmountsIn: "paise", Params: DefaultParams(), Years: []Year{}}
}

// Normalise puts the years in date order and fills anything a hand-edited
// file left out.
func (f *File) Normalise() {
	f.AmountsIn = "paise"
	if f.Years == nil {
		f.Years = []Year{}
	}
	for i := range f.Years {
		if f.Years[i].Values == nil {
			f.Years[i].Values = map[string]Paise{}
		}
	}
	sort.SliceStable(f.Years, func(i, j int) bool { return f.Years[i].End < f.Years[j].End })
}

// Check refuses a data file whose content this tool would misread.
func (f *File) Check() error {
	if f.AmountsIn != "paise" {
		return fmt.Errorf("the data file says its amounts are in %q; this tool reads only paise", f.AmountsIn)
	}
	seen := map[string]bool{}
	for _, y := range f.Years {
		if err := y.check(); err != nil {
			return err
		}
		if seen[y.End] {
			return fmt.Errorf("two years end on %s", y.End)
		}
		seen[y.End] = true
	}
	return f.Params.Check()
}

// Fingerprint identifies the parameter set, without the confirmation itself.
func (p Params) Fingerprint() string {
	p.ConfirmedFingerprint, p.ConfirmedAt = "", ""
	raw, _ := json.Marshal(p)
	sum := sha256.Sum256(append([]byte("cma-params-v1\n"), raw...))
	return hex.EncodeToString(sum[:8])
}

// Confirmed reports whether the operator confirmed exactly this set.
func (p Params) Confirmed() bool {
	return p.ConfirmedFingerprint != "" && p.ConfirmedFingerprint == p.Fingerprint()
}

// Confirm records the operator's check of the set they were shown. A stale
// screen — one showing a set that has since changed — cannot confirm.
func (p *Params) Confirm(shown string, now time.Time) error {
	if shown != p.Fingerprint() {
		return errors.New("the parameters changed after this screen was drawn; reload and check them again")
	}
	p.ConfirmedFingerprint = shown
	p.ConfirmedAt = now.Format("2006-01-02 15:04")
	return nil
}

// Check validates the parameter ranges.
func (p Params) Check() error {
	for name, bp := range map[string]int{
		"the second-method margin":   p.TandonMarginBP,
		"the turnover requirement":   p.TurnoverReqBP,
		"the turnover-method margin": p.TurnoverMarginBP,
	} {
		if bp < 0 || bp > 10_000 {
			return fmt.Errorf("%s must be between 0 and 100 per cent", name)
		}
	}
	if p.TurnoverMarginBP > p.TurnoverReqBP {
		return errors.New("the turnover-method margin cannot be larger than the requirement it is part of")
	}
	if p.TurnoverCapPaise < 0 {
		return errors.New("the turnover-method limit ceiling cannot be negative")
	}
	for name, v := range map[string]string{"minimum current ratio": p.MinCurrentRatio, "minimum DSCR": p.MinDSCR, "maximum TOL/TNW": p.MaxTOLTNW} {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if _, err := ParseHundredths(v); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func (y Year) check() error {
	if strings.TrimSpace(y.Label) == "" {
		return errors.New("every year needs a label, such as FY 2025-26")
	}
	if len(y.Label) > 40 {
		return fmt.Errorf("the year label %q is longer than 40 characters", y.Label)
	}
	if _, err := time.Parse("2006-01-02", y.End); err != nil {
		return fmt.Errorf("year %q: %q is not a balance-sheet date (YYYY-MM-DD)", y.Label, y.End)
	}
	if _, ok := KindLabel[y.Kind]; !ok {
		return fmt.Errorf("year %q: %q is not audited, provisional, estimated or projected", y.Label, y.Kind)
	}
	if y.Months < 1 || y.Months > 18 {
		return fmt.Errorf("year %q: a period of %d months is outside 1 to 18", y.Label, y.Months)
	}
	for key, v := range y.Values {
		line, ok := inputByKey[key]
		if !ok {
			return fmt.Errorf("year %q: %q is not a line of this tool's layout", y.Label, key)
		}
		if v < 0 && !line.AllowNeg {
			return fmt.Errorf("year %q: %s cannot be negative", y.Label, line.Label)
		}
		if v > MaxRupees*100 || v < -MaxRupees*100 {
			return fmt.Errorf("year %q: %s is more than one lakh crore rupees", y.Label, line.Label)
		}
	}
	return nil
}

// YearInput is a year as the form sends it: every amount as typed.
type YearInput struct {
	ID     string            `json:"id"`
	Label  string            `json:"label"`
	End    string            `json:"end"`
	Kind   string            `json:"kind"`
	Months int               `json:"months"`
	Values map[string]string `json:"values"`
}

// FieldError names one line the form must fix and what was typed in it.
type FieldError struct {
	Key     string `json:"key"`
	Message string `json:"message"`
}

// FieldErrors is every bad line at once, so a 60-line form is fixed in one pass.
type FieldErrors []FieldError

func (e FieldErrors) Error() string {
	parts := make([]string, len(e))
	for i, fe := range e {
		parts[i] = fe.Message
	}
	return strings.Join(parts, "; ")
}

// ParseYear turns the typed form into a Year. Nothing is saved unless every
// line reads cleanly. A blank line is stored as nothing and counts as zero.
func ParseYear(in YearInput) (Year, error) {
	y := Year{ID: strings.TrimSpace(in.ID), Label: strings.TrimSpace(in.Label), End: strings.TrimSpace(in.End),
		Kind: strings.TrimSpace(in.Kind), Months: in.Months, Values: map[string]Paise{}}
	var bad FieldErrors
	for key, raw := range in.Values {
		line, ok := inputByKey[key]
		if !ok {
			bad = append(bad, FieldError{Key: key, Message: fmt.Sprintf("%q is not a line of this tool's layout", key)})
			continue
		}
		if strings.TrimSpace(raw) == "" {
			continue
		}
		v, err := ParseRupees(raw, line.AllowNeg)
		if err != nil {
			bad = append(bad, FieldError{Key: key, Message: line.Label + ": " + err.Error()})
			continue
		}
		if v != 0 {
			y.Values[key] = v
		}
	}
	if len(bad) > 0 {
		sort.Slice(bad, func(i, j int) bool { return inputOrder[bad[i].Key] < inputOrder[bad[j].Key] })
		return Year{}, bad
	}
	if err := y.check(); err != nil {
		return Year{}, err
	}
	return y, nil
}

// PutYear adds a year, or replaces the one with the same ID.
func (f *File) PutYear(y Year, newID func() string) error {
	index := -1
	for i := range f.Years {
		if y.ID != "" && f.Years[i].ID == y.ID {
			index = i
			continue
		}
		if f.Years[i].End == y.End {
			return fmt.Errorf("%s already ends on %s; two columns cannot share a balance-sheet date", f.Years[i].Label, y.End)
		}
	}
	if index < 0 {
		if y.ID != "" {
			return fmt.Errorf("no year with id %q: it may have been deleted in another window", y.ID)
		}
		if len(f.Years) >= MaxYears {
			return fmt.Errorf("a file holds at most %d years", MaxYears)
		}
		y.ID = newID()
		f.Years = append(f.Years, y)
	} else {
		f.Years[index] = y
	}
	f.Normalise()
	return nil
}

// DeleteYear removes one column.
func (f *File) DeleteYear(id string) error {
	for i := range f.Years {
		if f.Years[i].ID == id {
			f.Years = append(f.Years[:i], f.Years[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no year with id %q", id)
}
