package ngo

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// IDCodes are the kinds of donor identification a Form 10BD row carries, in
// the order the statement numbers them. Compare with the template on the
// e-filing portal before uploading — check current rules.
var IDCodes = []string{
	1: "Permanent Account Number (PAN)",
	2: "Aadhaar Number",
	3: "Tax Identification Number (non-resident)",
	4: "Passport number",
	5: "Elector's photo identity number",
	6: "Driving License number",
	7: "Ration card number",
}

// Sections are the section codes a donation can be reported under.
var Sections = []string{
	"Section 80G",
	"Section 35(1)(ii)",
	"Section 35(1)(iia)",
	"Section 35(1)(iii)",
	"Section 80GGA(2)(a)",
	"Section 80GGA(2)(b)",
	"Section 80GGA(2)(c)",
}

// DonationTypes are the donation types of Form 10BD.
var DonationTypes = []string{"Corpus", "Specific grant", "Others"}

// Modes are the modes of receipt of Form 10BD.
var Modes = []string{"Cash", "Kind", "Electronic modes including account payee cheque/draft", "Others"}

// Donor is one person or organisation that gives.
type Donor struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	IDCode   int    `json:"idCode"`
	IDNumber string `json:"idNumber"`
}

// Donation is one receipt.
type Donation struct {
	ID      string `json:"id"`
	DonorID string `json:"donorId"`
	Date    Date   `json:"date"`
	Amount  Paise  `json:"amount"`
	Section string `json:"section"`
	Type    string `json:"type"`
	Mode    string `json:"mode"`
	Receipt string `json:"receipt"`
	// Foreign contribution under FCRA 2010: received into the FCRA account and
	// counted in the FC-4 tally.
	Foreign bool `json:"foreign"`
}

var (
	aadhaarPattern = regexp.MustCompile(`^[0-9]{12}$`)
	spaces         = regexp.MustCompile(`\s+`)
)

// CheckDonorID returns a problem with the donor's identification, or "".
// Every 10BD row needs one; a donor without it cannot be reported.
func CheckDonorID(d Donor) string {
	if d.IDCode < 1 || d.IDCode >= len(IDCodes) {
		return "no identification type recorded"
	}
	id := d.IDNumber
	switch {
	case id == "":
		return "no " + IDCodes[d.IDCode] + " recorded"
	case d.IDCode == 1 && !ValidPAN(id):
		return "PAN " + id + " is not five letters, four digits and a letter"
	case d.IDCode == 2 && !aadhaarPattern.MatchString(id):
		return "Aadhaar number must be twelve digits"
	}
	return ""
}

func cleanDonor(d Donor) Donor {
	d.Name = strings.TrimSpace(spaces.ReplaceAllString(d.Name, " "))
	d.Address = strings.TrimSpace(spaces.ReplaceAllString(d.Address, " "))
	d.IDNumber = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(d.IDNumber), " ", ""))
	return d
}

// PutDonor adds or updates a donor. A donor may be saved without an ID — the
// 10BD check will flag them — but two donors may not share one.
func (e *Entity) PutDonor(in Donor) (Donor, error) {
	in = cleanDonor(in)
	if in.Name == "" {
		return Donor{}, fmt.Errorf("the donor needs a name")
	}
	if in.IDCode < 0 || in.IDCode >= len(IDCodes) {
		return Donor{}, fmt.Errorf("identification type %d is not 1 to %d", in.IDCode, len(IDCodes)-1)
	}
	if in.IDNumber != "" {
		for _, other := range e.Donors {
			if other.ID != in.ID && other.IDCode == in.IDCode && other.IDNumber == in.IDNumber {
				return Donor{}, fmt.Errorf("%s %s already belongs to %s", IDCodes[in.IDCode], in.IDNumber, other.Name)
			}
		}
	}
	if in.ID != "" {
		for i := range e.Donors {
			if e.Donors[i].ID == in.ID {
				e.Donors[i] = in
				return in, nil
			}
		}
	} else {
		in.ID = NewID()
	}
	e.Donors = append(e.Donors, in)
	return in, nil
}

// DeleteDonor removes a donor who has no donations recorded.
func (e *Entity) DeleteDonor(id string) error {
	for _, d := range e.Donations {
		if d.DonorID == id {
			return fmt.Errorf("this donor has donations recorded; delete those first")
		}
	}
	for i := range e.Donors {
		if e.Donors[i].ID == id {
			e.Donors = append(e.Donors[:i], e.Donors[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("donor %q: %w", id, ErrNotFound)
}

// Donor finds a donor by id.
func (e *Entity) Donor(id string) (Donor, bool) {
	for _, d := range e.Donors {
		if d.ID == id {
			return d, true
		}
	}
	return Donor{}, false
}

// PutDonation adds or updates a donation.
func (e *Entity) PutDonation(in Donation) (Donation, error) {
	if _, ok := e.Donor(in.DonorID); !ok {
		return Donation{}, fmt.Errorf("the donation must name a donor already in the register")
	}
	if in.Date.IsZero() {
		return Donation{}, fmt.Errorf("the donation needs a date")
	}
	if in.Amount <= 0 {
		return Donation{}, fmt.Errorf("the donation amount must be more than nil")
	}
	if in.Section == "" {
		in.Section = Sections[0]
	}
	if !slices.Contains(Sections, in.Section) {
		return Donation{}, fmt.Errorf("section %q is not one of %s", in.Section, strings.Join(Sections, ", "))
	}
	if !slices.Contains(DonationTypes, in.Type) {
		return Donation{}, fmt.Errorf("donation type %q is not one of %s", in.Type, strings.Join(DonationTypes, ", "))
	}
	if !slices.Contains(Modes, in.Mode) {
		return Donation{}, fmt.Errorf("mode of receipt %q is not one of %s", in.Mode, strings.Join(Modes, "; "))
	}
	in.Receipt = strings.TrimSpace(in.Receipt)
	if in.ID != "" {
		for i := range e.Donations {
			if e.Donations[i].ID == in.ID {
				e.Donations[i] = in
				return in, nil
			}
		}
	} else {
		in.ID = NewID()
	}
	e.Donations = append(e.Donations, in)
	return in, nil
}

// DeleteDonation removes one donation.
func (e *Entity) DeleteDonation(id string) error {
	for i := range e.Donations {
		if e.Donations[i].ID == id {
			e.Donations = append(e.Donations[:i], e.Donations[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("donation %q: %w", id, ErrNotFound)
}

// ImportColumns is the header of the donation import file.
var ImportColumns = []string{"date", "donor name", "donor address", "id code", "id number", "amount", "section", "type", "mode", "receipt", "foreign"}

// ImportResult says what an import did. A bad line is skipped with a warning
// naming it; it never refuses the whole file.
type ImportResult struct {
	Added     int      `json:"added"`
	NewDonors int      `json:"newDonors"`
	Warnings  []string `json:"warnings"`
}

// ImportDonations reads a CSV of donations (ImportColumns, header row
// required). A donor is matched by identification type and number, or by
// exact name when no number is given; anyone unmatched is added. Short forms
// are accepted for mode and type: "cash", "kind", "electronic", "corpus".
func (e *Entity) ImportDonations(r io.Reader) (ImportResult, error) {
	res := ImportResult{Warnings: []string{}}
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	rows, err := reader.ReadAll()
	if err != nil {
		return res, fmt.Errorf("could not read the CSV: %w", err)
	}
	if len(rows) == 0 {
		return res, fmt.Errorf("the file is empty")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))] = i
	}
	for _, need := range []string{"date", "donor name", "amount"} {
		if _, ok := col[need]; !ok {
			return res, fmt.Errorf("the header has no %q column; expected %s", need, strings.Join(ImportColumns, ","))
		}
	}
	get := func(row []string, name string) string {
		if i, ok := col[name]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	for n, row := range rows[1:] {
		line := n + 2
		warn := func(format string, a ...any) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("line %d: ", line)+fmt.Sprintf(format, a...))
		}
		date, err := ParseDate(get(row, "date"))
		if err != nil || date.IsZero() {
			warn("date %q is not YYYY-MM-DD; skipped", get(row, "date"))
			continue
		}
		amount, err := ParseRupees(get(row, "amount"))
		if err != nil {
			warn("%v; skipped", err)
			continue
		}
		section := matchChoice(get(row, "section"), Sections, Sections[0])
		kind := matchChoice(get(row, "type"), DonationTypes, "Others")
		mode := matchChoice(get(row, "mode"), Modes, "")
		if section == "" || kind == "" || mode == "" {
			warn("section %q, type %q or mode %q is not one the statement accepts; skipped", get(row, "section"), get(row, "type"), get(row, "mode"))
			continue
		}
		code := 0
		if raw := get(row, "id code"); raw != "" {
			if code, err = strconv.Atoi(raw); err != nil || code < 1 || code >= len(IDCodes) {
				warn("id code %q is not 1 to %d; skipped", raw, len(IDCodes)-1)
				continue
			}
		}
		donor := cleanDonor(Donor{Name: get(row, "donor name"), Address: get(row, "donor address"), IDCode: code, IDNumber: get(row, "id number")})
		if donor.IDNumber != "" && donor.IDCode == 0 && ValidPAN(donor.IDNumber) {
			donor.IDCode = 1
		}
		donorID := ""
		for _, d := range e.Donors {
			if (donor.IDNumber != "" && d.IDCode == donor.IDCode && d.IDNumber == donor.IDNumber) ||
				(donor.IDNumber == "" && strings.EqualFold(d.Name, donor.Name)) {
				donorID = d.ID
				break
			}
		}
		if donorID == "" {
			added, err := e.PutDonor(donor)
			if err != nil {
				warn("%v; skipped", err)
				continue
			}
			donorID = added.ID
			res.NewDonors++
		}
		donation := Donation{
			DonorID: donorID, Date: date, Amount: amount,
			Section: section, Type: kind, Mode: mode,
			Receipt: get(row, "receipt"),
			Foreign: isYes(get(row, "foreign")),
		}
		if _, err := e.PutDonation(donation); err != nil {
			warn("%v; skipped", err)
			continue
		}
		res.Added++
	}
	return res, nil
}

// matchChoice accepts the full label, a case-insensitive prefix of it, or the
// bare section number ("80G").
func matchChoice(raw string, choices []string, fallback string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return fallback
	}
	for _, c := range choices {
		lc := strings.ToLower(c)
		if lc == raw || strings.HasPrefix(lc, raw) || strings.TrimPrefix(lc, "section ") == raw {
			return c
		}
	}
	return ""
}

func isYes(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "y", "yes", "true", "1", "fc":
		return true
	}
	return false
}
