package ngo

import (
	"cmp"
	"fmt"
	"slices"
)

// Status of one calendar item on the day asked about.
type Status string

const (
	Filed        Status = "filed"
	Overdue      Status = "overdue"
	DueSoon      Status = "due-soon"
	Upcoming     Status = "upcoming"
	Lapsed       Status = "lapsed"        // a registration expired without a renewal recorded
	ActionNeeded Status = "action-needed" // no date, but something is not done (CSR-1)
)

// Due is one item on the statutory calendar.
type Due struct {
	Key    string `json:"key"` // obligation|period — what a filing is recorded against
	ID     string `json:"id"`
	Title  string `json:"title"`
	Form   string `json:"form"`
	Regime string `json:"regime"`
	Period string `json:"period"`
	Due    Date   `json:"due"`
	Basis  string `json:"basis"`
	// Confirmed is false for a date we ship as a default the owner must check.
	Confirmed bool    `json:"confirmed"`
	Status    Status  `json:"status"`
	DaysLeft  int     `json:"daysLeft"`
	Filing    *Filing `json:"filing,omitempty"`
	Note      string  `json:"note,omitempty"`
}

const (
	basis10BD  = "Section 80G(5) and Rule 18AB, Income-tax Rules, 1962"
	basisITR7  = "Section 139(4A), Income-tax Act, 1961 — due date: check current rules"
	basisAudit = "Section 12A(1)(b) — form and due date: check current rules"
	basisFC4   = "Section 18, FCRA 2010; Rule 17, FCRA Rules, 2011"
	basis12AB  = "Section 12A(1)(ac) and Section 12AB, Income-tax Act, 1961"
	basis80G   = "First proviso to Section 80G(5), Income-tax Act, 1961"
	basisFCRAR = "Section 16, FCRA 2010 — last safe day: check current rules"
	basisCSR1  = "Rule 4(2), Companies (Corporate Social Responsibility Policy) Rules, 2014"
)

// Calendar lists everything due for the entity between from and to, judged as
// of asOf, earliest first. Annual items are listed when their due date falls
// in the window. Anything not recorded as filed stays on the list after its
// date has gone by — annual items back to the financial year before the
// window starts, registration renewals for good — so nothing drops off
// unnoticed. CSR-1, which has no date, is listed whenever the entity wants it.
func (r *Register) Calendar(e *Entity, asOf, from, to Date) []Due {
	p := r.Params
	out := []Due{}
	add := func(d Due, sticky bool) {
		if d.Due.IsZero() || (!d.Due.Before(from) && !d.Due.After(to)) {
			out = append(out, r.judge(e, d, asOf))
			return
		}
		if sticky && d.Due.Before(from) {
			if j := r.judge(e, d, asOf); j.Status != Filed {
				out = append(out, j)
			}
		}
	}

	for fy := FYOf(from) - 1; fy <= FYOf(to); fy++ {
		period := "FY " + fy.String()
		if e.Reg80G.Number != "" && fy >= 2021 {
			add(Due{ID: "10bd", Title: "Statement of donations received", Form: "Form 10BD", Regime: "Income tax", Period: period, Due: p.Due10BD.After(fy), Basis: basis10BD, Confirmed: true,
				Note: "Late fee under Section 234G for each day of default — check current rules."}, true)
			add(Due{ID: "10be", Title: "Donation certificates to donors", Form: "Form 10BE", Regime: "Income tax", Period: period, Due: p.Due10BD.After(fy), Basis: basis10BD, Confirmed: true,
				Note: "Downloaded from the e-filing portal once Form 10BD is filed, then issued to each donor."}, true)
		}
		add(Due{ID: "itr7", Title: "Return of income", Form: "ITR-7", Regime: "Income tax", Period: period, Due: p.DueITR7.After(fy), Basis: basisITR7}, true)
		if e.AuditRequired {
			add(Due{ID: "audit", Title: "Audit report", Form: "Form 10B / 10BB", Regime: "Income tax", Period: period, Due: p.DueAudit.After(fy), Basis: basisAudit}, true)
		}
		if e.FCRA.Held() && (e.FCRA.ValidFrom.IsZero() || !e.FCRA.ValidFrom.After(fy.End())) {
			add(Due{ID: "fc4", Title: "FCRA annual return", Form: "Form FC-4", Regime: "FCRA", Period: period, Due: p.DueFC4.After(fy), Basis: basisFC4, Confirmed: true,
				Note: "Filed for every year the certificate is held, including a year with no foreign contribution."}, true)
		}
	}

	if d, ok := renewal(e.Reg12AB, "12ab", "Section 12AB registration", basis12AB, p); ok {
		add(d, true)
	}
	if d, ok := renewal(e.Reg80G, "80g", "Section 80G approval", basis80G, p); ok {
		add(d, true)
	}
	if e.FCRA.Held() {
		window := e.FCRA.ValidTo.AddMonths(-p.FCRARenewalWindowMonths)
		add(Due{ID: "fcra-renewal", Title: "Renew FCRA registration certificate", Form: "Form FC-3C", Regime: "FCRA",
			Period: "valid to " + e.FCRA.ValidTo.String(), Due: e.FCRA.ValidTo.AddMonths(-p.FCRARenewalLeadMonths), Basis: basisFCRAR,
			Note: fmt.Sprintf("The renewal window opens %s, six months before expiry under Section 16(1).", window)}, true)
	}
	if e.CSR.Wanted {
		add(Due{ID: "csr1", Title: "Register to receive CSR funds", Form: "Form CSR-1", Regime: "Companies Act", Period: "one-time", Basis: basisCSR1, Confirmed: true}, false)
	}

	slices.SortStableFunc(out, func(a, b Due) int {
		if a.Due.IsZero() != b.Due.IsZero() {
			if a.Due.IsZero() {
				return 1
			}
			return -1
		}
		return cmp.Or(DaysBetween(b.Due, a.Due), cmp.Compare(a.Title, b.Title))
	})
	return out
}

// renewal is the 12AB or 80G application due before the registration runs
// out: a renewal for a regular one, a conversion for a provisional one.
func renewal(reg Registration, id, name, basis string, p Params) (Due, bool) {
	if !reg.Held() {
		return Due{}, false
	}
	d := Due{ID: id + "-renewal", Form: "Form 10AB", Regime: "Income tax", Period: "valid to " + reg.ValidTo.String(), Basis: basis, Confirmed: true,
		Due: reg.ValidTo.AddMonths(-p.RenewalLeadMonths)}
	if reg.Provisional {
		d.Title = "Convert provisional " + name + " to regular"
		if !reg.CommencedOn.IsZero() {
			d.Due = Earlier(d.Due, reg.CommencedOn.AddMonths(p.ProvisionalCommenceMonths))
			d.Note = "Due six months before the provisional registration expires or within six months of activities starting, whichever is earlier."
		} else {
			d.Note = "Record when activities started: the application is also due within six months of that, if earlier."
		}
	} else {
		d.Title = "Renew " + name
		d.Note = "The application is due at least six months before the registration expires."
	}
	return d, true
}

// judge fills in key, filing and status.
func (r *Register) judge(e *Entity, d Due, asOf Date) Due {
	d.Key = d.ID + "|" + d.Period
	if f, ok := e.Filings[d.Key]; ok {
		f := f
		d.Filing = &f
	}
	switch {
	case d.ID == "csr1":
		if e.CSR.Number != "" {
			d.Status = Filed
			d.Filing = &Filing{FiledOn: e.CSR.RegisteredOn, Ack: e.CSR.Number}
		} else {
			d.Status = ActionNeeded
		}
		if !e.Reg12AB.ValidOn(asOf) || !e.Reg80G.ValidOn(asOf) {
			d.Note = "Only an entity registered under Section 12A/12AB and Section 80G can register — one of them is missing or not valid on " + asOf.String() + "."
		} else {
			d.Note = "One-time registration with the Registrar; it gives the CSR registration number companies ask for."
		}
		return d
	case d.Filing != nil:
		d.Status = Filed
	}
	d.DaysLeft = DaysBetween(asOf, d.Due)
	if d.Status == Filed {
		return d
	}
	switch {
	case d.ID == "12ab-renewal" && e.Reg12AB.ValidTo.Before(asOf),
		d.ID == "80g-renewal" && e.Reg80G.ValidTo.Before(asOf),
		d.ID == "fcra-renewal" && e.FCRA.ValidTo.Before(asOf):
		d.Status = Lapsed
		d.Note = "The registration has expired with no renewal recorded. Take professional advice now: " + d.Note
	case d.DaysLeft < 0:
		d.Status = Overdue
	case d.DaysLeft <= r.Params.DueSoonDays:
		d.Status = DueSoon
	default:
		d.Status = Upcoming
	}
	return d
}

// Counts summarises a calendar for the header strip.
type Counts struct {
	Overdue  int `json:"overdue"`
	DueSoon  int `json:"dueSoon"`
	Upcoming int `json:"upcoming"`
	Filed    int `json:"filed"`
}

func Summarise(items []Due) Counts {
	var c Counts
	for _, d := range items {
		switch d.Status {
		case Overdue, Lapsed, ActionNeeded:
			c.Overdue++
		case DueSoon:
			c.DueSoon++
		case Upcoming:
			c.Upcoming++
		case Filed:
			c.Filed++
		}
	}
	return c
}
