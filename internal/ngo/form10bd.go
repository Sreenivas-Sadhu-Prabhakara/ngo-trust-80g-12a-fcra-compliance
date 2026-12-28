package ngo

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// BDRow is one line of the Form 10BD statement: every donation from one donor
// in the year with the same section, type and mode, added together.
type BDRow struct {
	Sr       int    `json:"sr"`
	DonorID  string `json:"donorId"`
	IDCode   int    `json:"idCode"`
	IDNumber string `json:"idNumber"`
	Section  string `json:"section"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	Type     string `json:"type"`
	Mode     string `json:"mode"`
	Amount   Paise  `json:"amount"`
	Count    int    `json:"count"` // donations behind this row
}

// Issue is something wrong or worth knowing in the statement. An error stops
// the upload file being produced; a warning does not.
type Issue struct {
	Level      string `json:"level"` // "error" or "warning"
	DonorID    string `json:"donorId,omitempty"`
	DonationID string `json:"donationId,omitempty"`
	Message    string `json:"message"`
}

// Statement is the statement of donations for one financial year: Form 10BD
// up to FY 2025-26, Form 113 from tax year 2026-27 (see FormsFor).
type Statement struct {
	FY       string  `json:"fy"`
	Form     string  `json:"form"`
	CertForm string  `json:"certForm"`
	Due      Date    `json:"due"`
	Rows     []BDRow `json:"rows"`
	Total    Paise   `json:"total"`
	Issues   []Issue `json:"issues"`
	Errors   int     `json:"errors"`
	Filing   *Filing `json:"filing,omitempty"`
	DaysLate int     `json:"daysLate"`
	// LateFee is the Section 234G figure at the per-day rate in Params, capped
	// at the donations in the statement.
	LateFee     Paise  `json:"lateFee"`
	LateFeeName string `json:"lateFeeName"`
}

// Form10BD builds the statement for a year from the donations recorded.
// Foreign contributions are included like any other donation; the owner
// decides with their CA whether a given receipt belongs in it.
func (r *Register) Form10BD(e *Entity, fy FY, asOf Date) Statement {
	forms := FormsFor(fy)
	st := Statement{FY: fy.String(), Form: forms.Statement, CertForm: forms.Certificate, LateFeeName: forms.LateFeeName, Due: r.Params.Due10BD.After(fy), Rows: []BDRow{}, Issues: []Issue{}}
	if newAct(fy) {
		st.Issues = append(st.Issues, Issue{Level: "warning", Message: forms.Statement + " (tax year " + fy.String() + ", Income-tax Act 2025): this file keeps the Form 10BD column layout and the 1961 Act section names. Neither has been checked against the Form 113 template — compare both on the e-filing portal before uploading."})
	}
	type key struct{ donor, section, kind, mode string }
	index := map[key]int{}
	badDonor := map[string]bool{}

	for _, d := range e.Donations {
		if !fy.Contains(d.Date) {
			continue
		}
		donor, ok := e.Donor(d.DonorID)
		if !ok {
			st.Issues = append(st.Issues, Issue{Level: "error", DonationID: d.ID, Message: "donation " + d.Receipt + " names a donor who is no longer in the register"})
			continue
		}
		if problem := CheckDonorID(donor); problem != "" && !badDonor[donor.ID] {
			badDonor[donor.ID] = true
			st.Issues = append(st.Issues, Issue{Level: "error", DonorID: donor.ID, Message: donor.Name + ": " + problem})
		}
		if d.Mode == "Cash" && d.Amount > r.Params.CashLimit {
			st.Issues = append(st.Issues, Issue{Level: "warning", DonationID: d.ID,
				Message: fmt.Sprintf("%s: cash donation of ₹%s on %s is above ₹%s — the donor gets no deduction for it under Section 80G(5D)", donor.Name, d.Amount.Rupees(), d.Date, r.Params.CashLimit.Rupees())})
		}
		if d.Mode == "Kind" && d.Section == "Section 80G" {
			st.Issues = append(st.Issues, Issue{Level: "warning", DonationID: d.ID,
				Message: donor.Name + ": a donation in kind on " + d.Date.String() + " does not qualify for a Section 80G deduction, which is for sums paid"})
		}
		k := key{donor.ID, d.Section, d.Type, d.Mode}
		i, seen := index[k]
		if !seen {
			i = len(st.Rows)
			index[k] = i
			st.Rows = append(st.Rows, BDRow{DonorID: donor.ID, IDCode: donor.IDCode, IDNumber: donor.IDNumber, Section: d.Section,
				Name: donor.Name, Address: donor.Address, Type: d.Type, Mode: d.Mode})
		}
		st.Rows[i].Amount += d.Amount
		st.Rows[i].Count++
		st.Total += d.Amount
	}

	slices.SortStableFunc(st.Rows, func(a, b BDRow) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.DonorID, b.DonorID),
			cmp.Compare(a.Section, b.Section), cmp.Compare(a.Type, b.Type), cmp.Compare(a.Mode, b.Mode))
	})
	for i := range st.Rows {
		st.Rows[i].Sr = i + 1
		if st.Rows[i].Address == "" {
			st.Issues = append(st.Issues, Issue{Level: "warning", DonorID: st.Rows[i].DonorID, Message: st.Rows[i].Name + ": no address recorded"})
		}
	}
	for _, is := range st.Issues {
		if is.Level == "error" {
			st.Errors++
		}
	}

	if f, ok := e.Filings["10bd|FY "+fy.String()]; ok {
		f := f
		st.Filing = &f
		st.DaysLate = max(0, DaysBetween(st.Due, f.FiledOn))
	} else {
		st.DaysLate = max(0, DaysBetween(st.Due, asOf))
	}
	st.LateFee = min(Paise(st.DaysLate)*r.Params.LateFeePerDay, st.Total)
	return st
}

// Form10BDColumns is the header row of the upload file.
var Form10BDColumns = []string{
	"Sr. No.", "Pre Acknowledgement Number", "ID Code", "Unique Identification Number", "Section Code",
	"Unique Registration Number (URN)", "Date of Issuance of Unique Registration Number",
	"Name of donor", "Address of donor", "Donation Type", "Mode of receipt", "Amount of donation (Indian rupees)",
}

// WriteForm10BDCSV writes the statement as the upload file. It refuses a
// statement with errors: a file the portal rejects, or worse accepts with a
// wrong PAN, is a donor who loses their deduction.
func WriteForm10BDCSV(w io.Writer, st Statement) error {
	if st.Errors > 0 {
		return fmt.Errorf("the statement has %d error(s) to fix first", st.Errors)
	}
	out := csv.NewWriter(w)
	if err := out.Write(Form10BDColumns); err != nil {
		return err
	}
	for _, row := range st.Rows {
		rec := []string{strconv.Itoa(row.Sr), "", strconv.Itoa(row.IDCode), row.IDNumber, row.Section, "", "",
			csvSafe(row.Name), csvSafe(row.Address), row.Type, row.Mode, row.Amount.Rupees()}
		if err := out.Write(rec); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

// csvSafe stops a spreadsheet treating a typed name as a formula.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
