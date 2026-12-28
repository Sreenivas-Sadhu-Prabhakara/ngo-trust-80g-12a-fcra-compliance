package ngo

import (
	"bytes"
	"strings"
	"testing"
)

func d(s string) Date {
	out, err := ParseDate(s)
	if err != nil {
		panic(err)
	}
	return out
}

func TestAddMonthsClampsToMonthEnd(t *testing.T) {
	cases := map[string]struct {
		in   string
		n    int
		want string
	}{
		"back into a leap February": {"2028-08-31", -6, "2028-02-29"},
		"back into February":        {"2026-08-31", -6, "2026-02-28"},
		"plain":                     {"2026-03-31", -6, "2025-09-30"},
		"forward over a year":       {"2025-11-30", 3, "2026-02-28"},
		"zero stays zero":           {"", 4, ""},
	}
	for name, c := range cases {
		if got := d(c.in).AddMonths(c.n).String(); got != c.want {
			t.Errorf("%s: %s %+d months = %s, want %s", name, c.in, c.n, got, c.want)
		}
	}
}

func TestFinancialYear(t *testing.T) {
	if FYOf(d("2026-03-31")) != 2025 || FYOf(d("2026-04-01")) != 2026 {
		t.Fatal("FY boundary is 1 April")
	}
	if FY(2025).String() != "2025-26" || FY(2099).String() != "2099-00" {
		t.Fatal("FY name")
	}
	if f, err := ParseFY("2025-26"); err != nil || f != 2025 {
		t.Fatalf("ParseFY: %v %v", f, err)
	}
	for _, bad := range []string{"2025-27", "x", "25-26"} {
		if _, err := ParseFY(bad); err == nil {
			t.Errorf("ParseFY(%q) accepted", bad)
		}
	}
	if got := (MonthDay{5, 31}).After(2025).String(); got != "2026-05-31" {
		t.Errorf("31 May after FY 2025-26 = %s", got)
	}
	if got := (MonthDay{1, 31}).After(2025).String(); got != "2027-01-31" {
		t.Errorf("31 Jan after FY 2025-26 = %s", got)
	}
	if (MonthDay{2, 29}).Validate() == nil || (MonthDay{13, 1}).Validate() == nil {
		t.Error("29 Feb and month 13 must be refused")
	}
}

func TestParseRupees(t *testing.T) {
	good := map[string]Paise{"2000": 200000, "1,23,456.5": 12345650, "₹ 10.05": 1005, ".5": 50, "Rs. 7": 700}
	for in, want := range good {
		if got, err := ParseRupees(in); err != nil || got != want {
			t.Errorf("ParseRupees(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "-5", "1.234", "1e5", "12345678901234", "1.", "abc"} {
		if _, err := ParseRupees(bad); err == nil {
			t.Errorf("ParseRupees(%q) accepted", bad)
		}
	}
	if Paise(12345650).Rupees() != "123456.50" || Paise(500).Rupees() != "5" || Paise(-5).Rupees() != "-0.05" {
		t.Error("Rupees formatting")
	}
}

// fixture: a trust with 12AB and 80G running to 31 March 2027, FCRA to 30 June
// 2027, and a few donations in FY 2025-26.
func fixture(t *testing.T) (*Register, *Entity) {
	t.Helper()
	r := New()
	e, err := r.PutEntity(Entity{
		Name: "Asha Seva Trust", Kind: Trust, PAN: "aaatA1234q",
		Reg12AB:       Registration{Number: "AAATA1234QE20211", ValidFrom: d("2022-04-01"), ValidTo: d("2027-03-31")},
		Reg80G:        Registration{Number: "AAATA1234QF20211", ValidFrom: d("2022-04-01"), ValidTo: d("2027-03-31")},
		FCRA:          Registration{Number: "094421234", ValidFrom: d("2022-07-01"), ValidTo: d("2027-06-30")},
		AuditRequired: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if e.PAN != "AAATA1234Q" {
		t.Fatalf("PAN not upper-cased: %s", e.PAN)
	}
	ent, _ := r.Find(e.ID)
	return r, ent
}

func addDonor(t *testing.T, e *Entity, name string, code int, id string) string {
	t.Helper()
	out, err := e.PutDonor(Donor{Name: name, Address: "Mysuru", IDCode: code, IDNumber: id})
	if err != nil {
		t.Fatal(err)
	}
	return out.ID
}

func give(t *testing.T, e *Entity, donor, date, amount, kind, mode string, foreign bool) {
	t.Helper()
	p, err := ParseRupees(amount)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.PutDonation(Donation{DonorID: donor, Date: d(date), Amount: p, Type: kind, Mode: mode, Foreign: foreign}); err != nil {
		t.Fatal(err)
	}
}

const electronic = "Electronic modes including account payee cheque/draft"

func TestForm10BDAggregatesAndValidates(t *testing.T) {
	r, e := fixture(t)
	ravi := addDonor(t, e, "Ravi Kumar", 1, "ABCPK1234L")
	meera := addDonor(t, e, "meera rao", 2, "1234 5678 9012")
	nobody := addDonor(t, e, "Walk-in donor", 0, "")

	give(t, e, ravi, "2025-04-10", "5000", "Others", electronic, false)
	give(t, e, ravi, "2026-03-31", "2500.50", "Others", electronic, false)
	give(t, e, ravi, "2025-06-01", "100000", "Corpus", electronic, false)
	give(t, e, meera, "2025-12-25", "3000", "Others", "Cash", false)
	give(t, e, nobody, "2025-08-15", "500", "Others", "Cash", false)
	give(t, e, ravi, "2026-04-01", "999", "Others", electronic, false) // next FY

	st := r.Form10BD(e, 2025, d("2026-05-01"))
	if st.Due.String() != "2026-05-31" {
		t.Fatalf("due %s", st.Due)
	}
	if len(st.Rows) != 4 {
		t.Fatalf("want 4 rows (Meera, Ravi corpus, Ravi others, walk-in), got %d: %+v", len(st.Rows), st.Rows)
	}
	if st.Rows[0].Name != "meera rao" || st.Rows[0].IDNumber != "123456789012" {
		t.Errorf("rows sort by name case-insensitively and Aadhaar is cleaned: %+v", st.Rows[0])
	}
	var others BDRow
	for _, row := range st.Rows {
		if row.DonorID == ravi && row.Type == "Others" {
			others = row
		}
	}
	if others.Amount != 750050 || others.Count != 2 {
		t.Errorf("Ravi's two 'Others' donations add to ₹7500.50: %+v", others)
	}
	if st.Total != 500000+250050+10000000+300000+50000 {
		t.Errorf("total %d", st.Total)
	}
	if st.Errors != 1 {
		t.Errorf("the walk-in donor without ID is one error, got %d: %+v", st.Errors, st.Issues)
	}
	var cashWarn bool
	for _, is := range st.Issues {
		cashWarn = cashWarn || (is.Level == "warning" && strings.Contains(is.Message, "80G(5D)"))
	}
	if !cashWarn {
		t.Error("₹3,000 cash is above the ₹2,000 limit and must be warned")
	}
	if err := WriteForm10BDCSV(&bytes.Buffer{}, st); err == nil {
		t.Error("a statement with errors must not produce an upload file")
	}

	// Fix the walk-in donor and the file comes out.
	if _, err := e.PutDonor(Donor{ID: nobody, Name: "=Walk-in donor", Address: "Mysuru", IDCode: 1, IDNumber: "AAAPZ9999Z"}); err != nil {
		t.Fatal(err)
	}
	st = r.Form10BD(e, 2025, d("2026-05-01"))
	var buf bytes.Buffer
	if err := WriteForm10BDCSV(&buf, st); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 5 || !strings.HasPrefix(lines[0], "Sr. No.,Pre Acknowledgement Number,ID Code") {
		t.Fatalf("csv:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), ",'=Walk-in donor,") {
		t.Error("a name starting with = must be neutralised for spreadsheets")
	}
	if !strings.Contains(buf.String(), "7500.50") {
		t.Error("amount with paise")
	}
}

func TestForm10BDLateFee(t *testing.T) {
	r, e := fixture(t)
	ravi := addDonor(t, e, "Ravi", 1, "ABCPK1234L")
	give(t, e, ravi, "2025-05-01", "1000", "Others", electronic, false)

	if st := r.Form10BD(e, 2025, d("2026-05-31")); st.DaysLate != 0 || st.LateFee != 0 {
		t.Errorf("on the due date nothing is late: %+v", st)
	}
	if st := r.Form10BD(e, 2025, d("2026-06-03")); st.DaysLate != 3 || st.LateFee != 600_00 {
		t.Errorf("3 days at ₹200: %d days, fee %d", st.DaysLate, st.LateFee)
	}
	// capped at the donations in the statement (₹1,000)
	if st := r.Form10BD(e, 2025, d("2026-07-31")); st.LateFee != 1000_00 {
		t.Errorf("fee is capped at the donations: %d", st.LateFee)
	}
	// once filed, lateness is fixed at the filing date
	if err := e.SetFiling("10bd|FY 2025-26", Filing{FiledOn: d("2026-06-01"), Ack: "123"}); err != nil {
		t.Fatal(err)
	}
	if st := r.Form10BD(e, 2025, d("2027-01-01")); st.DaysLate != 1 || st.LateFee != 200_00 {
		t.Errorf("filed one day late: %+v", st)
	}
}

func TestCertificatesNeedAFiledStatement(t *testing.T) {
	r, e := fixture(t)
	ravi := addDonor(t, e, "Ravi", 1, "ABCPK1234L")
	meera := addDonor(t, e, "Meera", 1, "ABCPM1234L")
	give(t, e, ravi, "2025-05-01", "1000", "Others", electronic, false)
	give(t, e, ravi, "2025-05-02", "4000", "Corpus", electronic, false)
	give(t, e, meera, "2025-05-03", "250", "Others", "Cash", false)

	set := r.Certificates(e, 2025, d("2026-05-01"))
	if set.Ready || len(set.Blocked) != 1 {
		t.Fatalf("not ready before filing: %+v", set)
	}
	_ = e.SetFiling("10bd|FY 2025-26", Filing{FiledOn: d("2026-05-20"), Ack: "ARN-998877"})
	set = r.Certificates(e, 2025, d("2026-05-21"))
	if !set.Ready || len(set.Certificates) != 2 {
		t.Fatalf("ready with two donors: %+v", set)
	}
	c := set.Certificates[1]
	if c.Donor.Name != "Ravi" || c.Total != 5000_00 || len(c.Rows) != 2 || c.ARN != "ARN-998877" || c.Number != "10BE/2025-26/0002" {
		t.Errorf("Ravi's certificate: %+v", c)
	}
}

func TestCalendarFY2025(t *testing.T) {
	r, e := fixture(t)
	cal := r.Calendar(e, d("2026-05-20"), d("2026-04-01"), d("2027-03-31"))
	want := map[string]string{
		"10bd|FY 2025-26":                  "2026-05-31",
		"10be|FY 2025-26":                  "2026-05-31",
		"audit|FY 2025-26":                 "2026-09-30",
		"12ab-renewal|valid to 2027-03-31": "2026-09-30",
		"80g-renewal|valid to 2027-03-31":  "2026-09-30",
		"itr7|FY 2025-26":                  "2026-10-31",
		"fc4|FY 2025-26":                   "2026-12-31",
		"fcra-renewal|valid to 2027-06-30": "2027-02-28",
	}
	got := map[string]Due{}
	for _, item := range cal {
		got[item.Key] = item
	}
	for key, due := range want {
		item, ok := got[key]
		if !ok {
			t.Errorf("missing %s", key)
			continue
		}
		if item.Due.String() != due {
			t.Errorf("%s due %s, want %s", key, item.Due, due)
		}
	}
	if len(cal) != len(want) {
		t.Errorf("want %d items, got %d", len(want), len(cal))
	}
	if got["10bd|FY 2025-26"].Status != DueSoon || got["10bd|FY 2025-26"].DaysLeft != 11 {
		t.Errorf("10BD 11 days out is due soon: %+v", got["10bd|FY 2025-26"])
	}
	if !got["itr7|FY 2025-26"].Confirmed || !got["fc4|FY 2025-26"].Confirmed || got["audit|FY 2025-26"].Confirmed {
		t.Error("ITR-7 of an audited trust is fixed by the Finance Act 2026 table; FC-4 by rule 17; the audit date is a default")
	}
	if got["12ab-renewal|valid to 2027-03-31"].Form != "Form 105" || got["10bd|FY 2025-26"].Form != "Form 10BD" || got["audit|FY 2025-26"].Form != "Form 10B / 10BB" {
		t.Error("as of May 2026 a renewal is applied for on Form 105; FY 2025-26 keeps the 1961 forms")
	}
	for i := 1; i < len(cal); i++ {
		if cal[i].Due.Before(cal[i-1].Due) {
			t.Fatal("calendar must be earliest first")
		}
	}
}

func TestRenewalStaysUntilFiledAndLapses(t *testing.T) {
	r, e := fixture(t)
	// A window after the 12AB renewal date still shows it, overdue.
	cal := r.Calendar(e, d("2026-12-01"), d("2026-11-01"), d("2027-01-31"))
	find := func(cal []Due, key string) *Due {
		for i := range cal {
			if cal[i].Key == key {
				return &cal[i]
			}
		}
		return nil
	}
	item := find(cal, "12ab-renewal|valid to 2027-03-31")
	if item == nil || item.Status != Overdue {
		t.Fatalf("an unfiled renewal must stay on the calendar, overdue: %+v", item)
	}
	// After expiry it is lapsed.
	cal = r.Calendar(e, d("2027-04-02"), d("2027-04-01"), d("2027-06-30"))
	if item := find(cal, "80g-renewal|valid to 2027-03-31"); item == nil || item.Status != Lapsed {
		t.Fatalf("expired with no renewal recorded is lapsed: %+v", item)
	}
	// Filed renewals drop off once their date is outside the window.
	_ = e.SetFiling("12ab-renewal|valid to 2027-03-31", Filing{FiledOn: d("2026-09-01"), Ack: "x"})
	cal = r.Calendar(e, d("2026-12-01"), d("2026-11-01"), d("2027-01-31"))
	if find(cal, "12ab-renewal|valid to 2027-03-31") != nil {
		t.Error("a filed renewal outside the window is not listed")
	}
}

func TestProvisionalConversionIsEarlierOfTwoDates(t *testing.T) {
	p := DefaultParams()
	reg := Registration{Number: "X", ValidFrom: d("2024-06-01"), ValidTo: d("2027-03-31"), Provisional: true}
	due, _ := renewal(reg, "12ab", "registration", "", p)
	if due.Due.String() != "2026-09-30" {
		t.Errorf("no commencement date: six months before expiry, got %s", due.Due)
	}
	reg.CommencedOn = d("2025-01-15")
	due, _ = renewal(reg, "12ab", "registration", "", p)
	if due.Due.String() != "2025-07-15" || !strings.HasPrefix(due.Title, "Convert provisional") {
		t.Errorf("activities started: six months after, got %s %q", due.Due, due.Title)
	}
}

func TestCSR1NeedsBothRegistrations(t *testing.T) {
	r, e := fixture(t)
	e.CSR.Wanted = true
	cal := r.Calendar(e, d("2026-05-01"), d("2026-04-01"), d("2026-06-30"))
	last := cal[len(cal)-1]
	if last.ID != "csr1" || last.Status != ActionNeeded || strings.Contains(last.Note, "missing") {
		t.Fatalf("CSR-1 undated, last, action needed, eligible: %+v", last)
	}
	e.Reg80G.ValidTo = d("2026-03-31")
	cal = r.Calendar(e, d("2026-05-01"), d("2026-04-01"), d("2026-06-30"))
	if last := cal[len(cal)-1]; !strings.Contains(last.Note, "not valid") {
		t.Errorf("an expired 80G makes the entity ineligible: %+v", last)
	}
	e.CSR.Number = "CSR00012345"
	cal = r.Calendar(e, d("2026-05-01"), d("2026-04-01"), d("2026-06-30"))
	if last := cal[len(cal)-1]; last.Status != Filed {
		t.Errorf("registered: %+v", last)
	}
}

func TestFCRAAdminCap(t *testing.T) {
	r, e := fixture(t)
	gf := addDonor(t, e, "Global Fund", 3, "US-77")
	give(t, e, gf, "2025-07-01", "1000000", "Specific grant", electronic, true)
	give(t, e, gf, "2026-04-01", "999", "Others", electronic, true) // next FY

	s := r.FCRA(e, 2025)
	if s.RecordedReceipts != 1000000_00 || s.Received != 1000000_00 || s.RecordedCount != 1 {
		t.Fatalf("receipts: %+v", s)
	}
	e.FCRAYears["2025-26"] = FCRAYear{Admin: 200000_00}
	if s = r.FCRA(e, 2025); !s.Within || s.Headroom != 0 || s.AdminShareBasisPoints != 2000 {
		t.Errorf("exactly 20%% is within: %+v", s)
	}
	e.FCRAYears["2025-26"] = FCRAYear{Admin: 200000_01}
	if s = r.FCRA(e, 2025); s.Within || s.Headroom != -1 {
		t.Errorf("one paisa over is not within: %+v", s)
	}
	e.FCRAYears["2025-26"] = FCRAYear{Received: 500000_00, Admin: 100000_00}
	if s = r.FCRA(e, 2025); s.Received != 500000_00 || !s.Within {
		t.Errorf("owner's own figure wins: %+v", s)
	}
}

func TestImportDonations(t *testing.T) {
	_, e := fixture(t)
	existing := addDonor(t, e, "Ravi", 1, "ABCPK1234L")
	csv := "\ufeffDate,Donor name,Donor address,ID code,ID number,Amount,Section,Type,Mode,Receipt,Foreign\n" +
		"2025-05-01,Ravi K,Mysuru,1,abcpk1234l,\"1,000\",80G,others,electronic,R1,\n" +
		"2025-05-02,New Person,Bengaluru,,ABCPN1234L,250.5,,corpus,cash,R2,no\n" +
		"2025-05-03,Bad Date,,,,10,,,cash,R3,\n" +
		"2025-05-04,Bad Mode,,,,10,,,cheque,R4,\n" +
		"2025-05-05,Grant,London,3,UK-1,5000,,specific,electronic,R5,yes\n"
	res, err := e.ImportDonations(strings.NewReader(strings.Replace(csv, "2025-05-03", "03/05/2025", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if res.Added != 3 || res.NewDonors != 2 || len(res.Warnings) != 2 {
		t.Fatalf("result %+v", res)
	}
	if e.Donations[0].DonorID != existing || e.Donations[0].Amount != 1000_00 {
		t.Errorf("matched by PAN: %+v", e.Donations[0])
	}
	if e.Donations[1].Type != "Corpus" || e.Donations[1].Mode != "Cash" {
		t.Errorf("short forms: %+v", e.Donations[1])
	}
	if !e.Donations[2].Foreign || e.Donations[2].Type != "Specific grant" {
		t.Errorf("foreign grant: %+v", e.Donations[2])
	}
	if _, err := e.ImportDonations(strings.NewReader("name,amount\nx,1\n")); err == nil {
		t.Error("a file without a date column is refused")
	}
}

func TestEntityAndDonorEdits(t *testing.T) {
	r, e := fixture(t)
	ravi := addDonor(t, e, "Ravi", 1, "ABCPK1234L")
	if _, err := e.PutDonor(Donor{Name: "Copy", IDCode: 1, IDNumber: "ABCPK1234L"}); err == nil {
		t.Error("two donors cannot share a PAN")
	}
	give(t, e, ravi, "2025-05-01", "10", "Others", "Cash", false)
	if err := e.DeleteDonor(ravi); err == nil {
		t.Error("a donor with donations cannot be deleted")
	}
	if _, err := e.PutDonation(Donation{DonorID: ravi, Date: d("2025-05-01"), Amount: 0, Type: "Others", Mode: "Cash"}); err == nil {
		t.Error("nil amount refused")
	}
	if _, err := e.PutDonation(Donation{DonorID: ravi, Date: d("2025-05-01"), Amount: 1, Type: "Gift", Mode: "Cash"}); err == nil {
		t.Error("unknown type refused")
	}

	// A profile save keeps the donors.
	profile := *e
	profile.Donors, profile.Donations = nil, nil
	profile.Name = "Asha Seva Trust (renamed)"
	saved, err := r.PutEntity(profile)
	if err != nil || len(saved.Donors) != 1 || len(saved.Donations) != 1 {
		t.Fatalf("profile save lost the register: %v %+v", err, saved)
	}
	if _, err := r.PutEntity(Entity{Name: "X", PAN: "123"}); err == nil {
		t.Error("bad PAN refused")
	}
	if _, err := r.PutEntity(Entity{Name: "X", Reg12AB: Registration{Number: "N"}}); err == nil {
		t.Error("registration number without expiry refused")
	}
	if err := r.DeleteEntity(e.ID); err != nil || len(r.Entities) != 0 {
		t.Error("delete entity")
	}
}

func TestParamsValidate(t *testing.T) {
	if err := DefaultParams().Validate(); err != nil {
		t.Fatal(err)
	}
	p := DefaultParams()
	p.FCRARenewalLeadMonths = 7
	if p.Validate() == nil {
		t.Error("lead longer than window refused")
	}
	p = DefaultParams()
	p.DueFC4 = MonthDay{2, 30}
	if p.Validate() == nil {
		t.Error("30 February refused")
	}
}

func TestChecklistTicks(t *testing.T) {
	_, e := fixture(t)
	if err := e.SetTick(TickKey("fc4", "FY 2025-26", "nil"), true); err != nil {
		t.Fatal(err)
	}
	if e.SetTick("bad", true) == nil {
		t.Error("malformed key refused")
	}
	views := e.ChecklistViews("FY 2025-26")
	if views[0].ID != "fc4" || views[0].Count != 1 || !views[0].Done["nil"] {
		t.Errorf("fc4 view: %+v", views[0])
	}
	if e.ChecklistViews("FY 2024-25")[0].Count != 0 {
		t.Error("ticks are per period")
	}
	seen := map[string]bool{}
	for _, c := range Checklists {
		for _, it := range c.Items {
			k := c.ID + it.ID
			if seen[k] {
				t.Errorf("duplicate item id %s", k)
			}
			seen[k] = true
		}
	}
}

func TestUnfiledAnnualItemStaysBeforeWindow(t *testing.T) {
	r, e := fixture(t)
	has := func(cal []Due, key string) bool {
		for _, it := range cal {
			if it.Key == key {
				return it.Status == Overdue
			}
		}
		return false
	}
	cal := r.Calendar(e, d("2026-12-08"), d("2026-06-11"), d("2027-12-08"))
	if !has(cal, "10bd|FY 2025-26") {
		t.Fatal("an unfiled 10BD due before the window must still show, overdue")
	}
	_ = e.SetFiling("10bd|FY 2025-26", Filing{FiledOn: d("2026-05-30")})
	if has(r.Calendar(e, d("2026-12-08"), d("2026-06-11"), d("2027-12-08")), "10bd|FY 2025-26") {
		t.Error("once filed it drops out of a later window")
	}
}
