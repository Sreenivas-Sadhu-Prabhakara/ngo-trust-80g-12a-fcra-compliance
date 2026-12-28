package ngo

import (
	"encoding/json"
	"strings"
	"testing"
)

func item(cal []Due, key string) *Due {
	for i := range cal {
		if cal[i].Key == key {
			return &cal[i]
		}
	}
	return nil
}

// ITR-7: 31 October only for companies and audited entities; an unaudited
// entity files by 31 July, or 31 August from FY 2025-26 with business income.
func TestITR7DueByAuditAndYear(t *testing.T) {
	p := DefaultParams()
	cases := []struct {
		name     string
		e        Entity
		fy       FY
		want     string
		settled  bool
		ruleHint string
	}{
		{"audited trust", Entity{Kind: Trust, AuditRequired: true}, 2025, "2026-10-31", true, "audited"},
		{"unaudited Section 8 company", Entity{Kind: Section8}, 2025, "2026-10-31", true, "company"},
		{"business income, last year of the old rule", Entity{Kind: Trust, BusinessIncome: true}, 2024, "2025-07-31", true, "not audited"},
		{"business income, first year of the new rule", Entity{Kind: Trust, BusinessIncome: true}, 2025, "2026-08-31", true, "business"},
		{"no business income, old rule", Entity{Kind: Society}, 2024, "2025-07-31", true, "not audited"},
		{"no business income, new rule: 31 July with the caveat", Entity{Kind: Trust}, 2025, "2026-07-31", false, "confirm with your CA"},
		{"tax year 2026-27, 2025 Act", Entity{Kind: Trust}, 2026, "2027-07-31", false, "confirm with your CA"},
	}
	for _, c := range cases {
		due, rule, settled := p.ITR7Due(&c.e, c.fy)
		if due.String() != c.want || settled != c.settled || !strings.Contains(rule, c.ruleHint) {
			t.Errorf("%s: %s %v %q, want %s %v ~%q", c.name, due, settled, rule, c.want, c.settled, c.ruleHint)
		}
	}

	r, e := fixture(t)
	e.AuditRequired = false
	cal := r.Calendar(e, d("2026-05-20"), d("2026-04-01"), d("2027-03-31"))
	if it := item(cal, "itr7|FY 2025-26"); it == nil || it.Due.String() != "2026-07-31" || it.Confirmed {
		t.Fatalf("an unaudited trust is not told 31 October: %+v", it)
	}
	if item(cal, "audit|FY 2025-26") != nil {
		t.Error("no audit report when no audit is required")
	}
}

// Forms 113, 114 and 112 from tax year 2026-27; the 1961 names before.
func TestFormNamesByYear(t *testing.T) {
	if f := FormsFor(2025); f.Statement != "Form 10BD" || f.Certificate != "Form 10BE" || f.Audit != "Form 10B / 10BB" {
		t.Errorf("FY 2025-26: %+v", f)
	}
	if f := FormsFor(2026); f.Statement != "Form 113" || f.Certificate != "Form 114" || f.Audit != "Form 112" || !strings.Contains(f.StatementBasis, "354(1)") {
		t.Errorf("tax year 2026-27: %+v", f)
	}

	r, e := fixture(t)
	ravi := addDonor(t, e, "Ravi", 1, "ABCPK1234L")
	give(t, e, ravi, "2026-03-31", "1000", "Others", electronic, false)
	give(t, e, ravi, "2026-04-01", "2000", "Others", electronic, false)
	old := r.Form10BD(e, 2025, d("2026-05-01"))
	if old.Form != "Form 10BD" || len(old.Issues) != 0 {
		t.Errorf("FY 2025-26 statement: %+v", old)
	}
	st := r.Form10BD(e, 2026, d("2027-05-01"))
	if st.Form != "Form 113" || st.CertForm != "Form 114" || st.Due.String() != "2027-05-31" || st.Errors != 0 || len(st.Issues) != 1 || !strings.Contains(st.Issues[0].Message, "Form 113 template") {
		t.Errorf("tax year 2026-27 statement: %+v", st)
	}
	_ = e.SetFiling("10bd|FY 2026-27", Filing{FiledOn: d("2027-05-20"), Ack: "ARN-1"})
	set := r.Certificates(e, 2026, d("2027-05-21"))
	if !set.Ready || set.Form != "Form 114" || set.Certificates[0].Number != "114/2026-27/0001" {
		t.Errorf("tax year 2026-27 certificates: %+v", set)
	}
	cal := r.Calendar(e, d("2027-05-01"), d("2027-04-01"), d("2027-12-31"))
	if it := item(cal, "10bd|FY 2026-27"); it == nil || it.Form != "Form 113" {
		t.Errorf("calendar names Form 113: %+v", it)
	}
	if it := item(cal, "audit|FY 2026-27"); it == nil || it.Form != "Form 112" {
		t.Errorf("calendar names Form 112: %+v", it)
	}
}

// A renewal applied for on 31 March 2026 is Form 10AB; from 1 April, Form 105.
func TestRenewalFormByApplicationDate(t *testing.T) {
	r, e := fixture(t)
	e.Reg80G.ValidTo = d("2026-09-30") // renewal due 2026-03-31
	key := "80g-renewal|valid to 2026-09-30"
	if it := item(r.Calendar(e, d("2026-03-31"), d("2026-01-01"), d("2026-12-31")), key); it == nil || it.Form != "Form 10AB" || !strings.Contains(it.Basis, "1961") {
		t.Fatalf("applying on 31 March 2026: %+v", it)
	}
	if it := item(r.Calendar(e, d("2026-04-01"), d("2026-01-01"), d("2026-12-31")), key); it == nil || it.Form != "Form 105" || !strings.Contains(it.Basis, "354") {
		t.Fatalf("applying on 1 April 2026: %+v", it)
	}
	_ = e.SetFiling(key, Filing{FiledOn: d("2026-03-15"), Ack: "ACK"})
	if it := item(r.Calendar(e, d("2026-06-01"), d("2026-01-01"), d("2026-12-31")), key); it == nil || it.Form != "Form 10AB" {
		t.Errorf("a renewal filed in March 2026 stays on Form 10AB: %+v", it)
	}
}

func TestFCRA2026Rules(t *testing.T) {
	r, e := fixture(t) // FCRA valid to 2027-06-30: last safe day 2027-02-28, so FY 2024-25 and 2025-26 count
	cal := r.Calendar(e, d("2026-12-28"), d("2026-07-01"), d("2027-12-31"))
	fc6f := item(cal, "fc6f|one-time")
	if fc6f == nil || fc6f.Due.String() != "2027-06-21" || fc6f.Form != "Form FC-6F" {
		t.Fatalf("FC-6F by 21 June 2027: %+v", fc6f)
	}
	if Paise(10_00_000_00).Grouped() != "10,00,000" || Paise(1_23_45_678_50).Grouped() != "1,23,45,678.50" || Paise(999_00).Grouped() != "999" {
		t.Error("Indian grouping")
	}
	renew := item(cal, "fcra-renewal|valid to 2027-06-30")
	if renew == nil || !strings.Contains(renew.Note, "FY 2024-25 and FY 2025-26") || !strings.Contains(renew.Note, "not recorded") || !strings.Contains(renew.Note, "₹10,00,000") {
		t.Fatalf("utilisation not entered must say so: %+v", renew)
	}
	under, exact := Paise(5_00_000_00), Paise(5_00_000_00)
	e.FCRAYears["2024-25"] = FCRAYear{Utilised: &under}
	e.FCRAYears["2025-26"] = FCRAYear{Utilised: &exact}
	if renew = item(r.Calendar(e, d("2026-12-28"), d("2026-07-01"), d("2027-12-31")), "fcra-renewal|valid to 2027-06-30"); !strings.Contains(renew.Note, "at or above") {
		t.Errorf("exactly ₹10 lakh meets the minimum: %s", renew.Note)
	}
	short := exact - 1
	e.FCRAYears["2025-26"] = FCRAYear{Utilised: &short}
	if renew = item(r.Calendar(e, d("2026-12-28"), d("2026-07-01"), d("2027-12-31")), "fcra-renewal|valid to 2027-06-30"); !strings.Contains(renew.Note, "BELOW") {
		t.Errorf("one paisa short is below: %s", renew.Note)
	}
	// The day before the rules, the renewal carries no utilisation test.
	if renew = item(r.Calendar(e, d("2026-06-21"), d("2026-01-01"), d("2027-12-31")), "fcra-renewal|valid to 2027-06-30"); strings.Contains(renew.Note, "utilised") {
		t.Errorf("21 June 2026 is before the rules: %s", renew.Note)
	}
	if renew = item(r.Calendar(e, d("2026-06-22"), d("2026-01-01"), d("2027-12-31")), "fcra-renewal|valid to 2027-06-30"); !strings.Contains(renew.Note, "utilised") {
		t.Errorf("22 June 2026 is the first day of the rules: %s", renew.Note)
	}

	// FC-4: the FY 2024-25 return (due 31 Dec 2025) is the old form; FY 2025-26 (due 31 Dec 2026) the amended one.
	cal = r.Calendar(e, d("2026-12-28"), d("2025-12-01"), d("2026-12-31"))
	if it := item(cal, "fc4|FY 2024-25"); it == nil || strings.Contains(it.Basis, "3272") {
		t.Errorf("FY 2024-25 FC-4: %+v", it)
	}
	if it := item(cal, "fc4|FY 2025-26"); it == nil || !strings.Contains(it.Basis, "3272") || !strings.Contains(it.Note, "UDIN") {
		t.Errorf("FY 2025-26 FC-4: %+v", it)
	}
	ids := func(period string) string {
		for _, v := range e.ChecklistViews(period) {
			if v.ID == "fc4" {
				out := []string{}
				for _, it := range v.Items {
					out = append(out, it.ID)
				}
				return strings.Join(out, ",")
			}
		}
		return ""
	}
	if strings.Contains(ids("FY 2024-25"), "udin") || !strings.Contains(ids("FY 2025-26"), "udin") {
		t.Errorf("new FC-4 lines from FY 2025-26 only: %s / %s", ids("FY 2024-25"), ids("FY 2025-26"))
	}
}

// A file saved by the earlier version opens with the owner's own figures
// kept, the new parameters at their defaults, and no utilisation invented.
func TestOldFileOpens(t *testing.T) {
	old := `{"params":{"renewalLeadMonths":6,"provisionalCommenceMonths":6,"due10BD":{"month":5,"day":31},"dueITR7":{"month":10,"day":31},"dueAudit":{"month":9,"day":30},"dueFC4":{"month":12,"day":31},"lateFeePerDay":15000,"cashLimit":200000,"fcraRenewalWindowMonths":6,"fcraRenewalLeadMonths":4,"fcraAdminCapPercent":20,"dueSoonDays":45},
	"entities":[{"id":"a","name":"Old Trust","kind":"trust","auditRequired":false,"fcra":{"number":"1","validTo":"2027-06-30"},"fcraYears":{"2025-26":{"received":100,"admin":10}}}]}`
	r := New()
	if err := json.Unmarshal([]byte(old), r); err != nil {
		t.Fatal(err)
	}
	r.Normalise()
	if r.Params.LateFeePerDay != 150_00 || r.Params.DueSoonDays != 45 {
		t.Errorf("the owner's own figures were reset: %+v", r.Params)
	}
	if r.Params.DueITR7NoAudit != (MonthDay{7, 31}) || r.Params.DueITR7NoAuditBusiness != (MonthDay{8, 31}) || r.Params.FCRARenewalMinUtilised != 10_00_000_00 {
		t.Errorf("new parameters take their defaults: %+v", r.Params)
	}
	e := &r.Entities[0]
	if e.FCRAYears["2025-26"].Utilised != nil || e.FCRAYears["2025-26"].Received != 100 {
		t.Errorf("old FCRA year: %+v", e.FCRAYears["2025-26"])
	}
	if it := item(r.Calendar(e, d("2026-05-20"), d("2026-04-01"), d("2027-03-31")), "itr7|FY 2025-26"); it == nil || it.Due.String() != "2026-07-31" {
		t.Errorf("the saved 31 October no longer reaches an unaudited trust: %+v", it)
	}
}

// Review: Circular 07/2026 moved the FY 2025-26 return of companies and audited
// entities to 21 November 2026 and their audit report to 21 October 2026 —
// shown from the circular's date only, never for an unaudited entity, and
// never pulling an owner's later date earlier.
func TestCircular072026Extension(t *testing.T) {
	r, e := fixture(t)
	e.AuditRequired = true
	at := func(asOf, key string) *Due {
		return item(r.Calendar(e, d(asOf), d("2026-04-01"), d("2027-12-31")), key)
	}
	if it := at("2026-09-27", "itr7|FY 2025-26"); it == nil || it.Due.String() != "2026-10-31" {
		t.Errorf("the day before the circular: %+v", it)
	}
	itr, audit := at("2026-09-28", "itr7|FY 2025-26"), at("2026-09-28", "audit|FY 2025-26")
	if itr == nil || itr.Due.String() != "2026-11-21" || !strings.Contains(itr.Basis, "07/2026") {
		t.Errorf("audited return, from the circular: %+v", itr)
	}
	if audit == nil || audit.Due.String() != "2026-10-21" || !strings.Contains(audit.Basis, "07/2026") {
		t.Errorf("audit report, from the circular: %+v", audit)
	}
	_ = e.SetFiling("itr7|FY 2025-26", Filing{FiledOn: d("2026-11-15"), Ack: "ITR"})
	if it := at("2026-12-29", "itr7|FY 2025-26"); it.Status != Filed || it.Due.String() != "2026-11-21" {
		t.Errorf("filed 15 November is inside the extended date: %+v", it)
	}
	if it := at("2026-12-29", "itr7|FY 2026-27"); it == nil || it.Due.String() != "2027-10-31" {
		t.Errorf("only FY 2025-26 is extended: %+v", it)
	}
	r.Params.DueITR7 = MonthDay{11, 30}
	if it := at("2026-12-29", "itr7|FY 2025-26"); it.Due.String() != "2026-11-30" {
		t.Errorf("an owner's later date stays: %+v", it)
	}
	r.Params, e.AuditRequired = DefaultParams(), false
	if it := at("2026-12-29", "itr7|FY 2025-26"); it.Due.String() != "2026-07-31" {
		t.Errorf("an unaudited trust is not extended: %+v", it)
	}
	e.Kind = Section8
	if it := at("2026-12-29", "itr7|FY 2025-26"); it.Due.String() != "2026-11-21" {
		t.Errorf("a Section 8 company is at Sl. No. 2 too: %+v", it)
	}
}

// Review: a Form 113 statement must not call its late fee "Section 234G".
func TestLateFeeNameByYear(t *testing.T) {
	r, e := fixture(t)
	if n := r.Form10BD(e, 2025, d("2026-06-05")).LateFeeName; n != "Section 234G fee" {
		t.Errorf("FY 2025-26: %q", n)
	}
	if n := r.Form10BD(e, 2026, d("2027-06-05")).LateFeeName; strings.HasPrefix(n, "Section 234G") || !strings.Contains(n, "not checked") {
		t.Errorf("tax year 2026-27: %q", n)
	}
}
