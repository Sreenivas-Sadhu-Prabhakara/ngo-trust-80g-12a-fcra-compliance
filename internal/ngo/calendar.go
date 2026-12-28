package ngo

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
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
	basisFC4      = "Section 18, FCRA 2010; Rule 17, FCRA Rules, 2011"
	basisFC4_2026 = "Section 18, FCRA 2010; Rule 17, FCRA Rules, 2011, as amended by S.O. 3272(E) from 22 June 2026"
	basis12AB1961 = "Section 12A(1)(ac) and Section 12AB, Income-tax Act, 1961"
	basis80G1961  = "First proviso to Section 80G(5), Income-tax Act, 1961"
	basisFCRAR    = "Section 16, FCRA 2010 — last safe day: check current rules"
	basisFC6F     = "FCRA Rules, 2011 as amended by the FCRA (Amendment) Rules, 2026, S.O. 3272(E), in force 22 June 2026"
	basisCSR1     = "Rule 4(2), Companies (Corporate Social Responsibility Policy) Rules, 2014"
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

	// appliedOn is the day an application was made, or for one not yet made
	// the day asked about: "if you apply today".
	appliedOn := func(id, period string) Date {
		if f, ok := e.Filings[id+"|"+period]; ok && !f.FiledOn.IsZero() {
			return f.FiledOn
		}
		return asOf
	}

	for fy := FYOf(from) - 1; fy <= FYOf(to); fy++ {
		period := "FY " + fy.String()
		forms := FormsFor(fy)
		if e.Reg80G.Number != "" && fy >= 2021 {
			add(Due{ID: "10bd", Title: "Statement of donations received", Form: forms.Statement, Regime: "Income tax", Period: period, Due: p.Due10BD.After(fy), Basis: forms.StatementBasis, Confirmed: true,
				Note: forms.LateFeeNote}, true)
			add(Due{ID: "10be", Title: "Donation certificates to donors", Form: forms.Certificate, Regime: "Income tax", Period: period, Due: p.Due10BD.After(fy), Basis: forms.StatementBasis, Confirmed: true,
				Note: "Downloaded from the e-filing portal once " + forms.Statement + " is filed, then issued to each donor."}, true)
		}
		due, rule, settled := p.ITR7Due(e, fy)
		auditDue, auditBasis := p.DueAudit.After(fy), forms.AuditBasis
		// Only once the circular existed, and never to move a later date of the owner's earlier.
		if fy == 2025 && (e.Kind == Section8 || e.AuditRequired) && !asOf.Before(Circular072026On) {
			if Circular072026ITR.After(due) {
				due, rule = Circular072026ITR, rule+"; "+circular072026+" (was 31 October)"
			}
			if Circular072026Audit.After(auditDue) {
				auditDue, auditBasis = Circular072026Audit, auditBasis+"; "+circular072026+" to 21 October 2026"
			}
		}
		add(Due{ID: "itr7", Title: "Return of income", Form: "ITR-7", Regime: "Income tax", Period: period, Due: due, Basis: forms.ReturnBasis + " — " + rule, Confirmed: settled,
			Note: strings.TrimSpace(forms.Note + " 30 November instead if the entity must report international or specified domestic transactions.")}, true)
		if e.AuditRequired {
			add(Due{ID: "audit", Title: "Audit report", Form: forms.Audit, Regime: "Income tax", Period: period, Due: auditDue, Basis: auditBasis}, true)
		}
		if e.FCRA.Held() && (e.FCRA.ValidFrom.IsZero() || !e.FCRA.ValidFrom.After(fy.End())) {
			fc4 := Due{ID: "fc4", Title: "FCRA annual return", Form: "Form FC-4", Regime: "FCRA", Period: period, Due: p.DueFC4.After(fy), Basis: basisFC4, Confirmed: true,
				Note: "Filed for every year the certificate is held, including a year with no foreign contribution."}
			if !fc4.Due.Before(FCRARules2026From) {
				fc4.Basis = basisFC4_2026
				fc4.Note += " The amended FC-4 also asks for website and social media accounts, a detailed activity report, the UDIN on the CA certificate and the original donor behind any intermediary."
			}
			add(fc4, true)
		}
	}

	for _, reg := range []struct {
		r        Registration
		id, name string
		basis80G bool
	}{{e.Reg12AB, "12ab", "Section 12AB registration", false}, {e.Reg80G, "80g", "Section 80G approval", true}} {
		if !reg.r.Held() {
			continue
		}
		form, b12, b80 := RenewalForm(appliedOn(reg.id+"-renewal", "valid to "+reg.r.ValidTo.String()))
		basis := b12
		if reg.basis80G {
			basis = b80
		}
		d, _ := renewal(reg.r, reg.id, reg.name, basis, p)
		d.Form = form
		add(d, true)
	}
	if e.FCRA.Held() {
		window := e.FCRA.ValidTo.AddMonths(-p.FCRARenewalWindowMonths)
		d := Due{ID: "fcra-renewal", Title: "Renew FCRA registration certificate", Form: "Form FC-3C", Regime: "FCRA",
			Period: "valid to " + e.FCRA.ValidTo.String(), Due: e.FCRA.ValidTo.AddMonths(-p.FCRARenewalLeadMonths), Basis: basisFCRAR,
			Note: fmt.Sprintf("The renewal window opens %s, six months before expiry under Section 16(1).", window)}
		if !appliedOn(d.ID, d.Period).Before(FCRARules2026From) {
			when := d.Due // the last safe day, until an application is recorded
			if f, ok := e.Filings[d.ID+"|"+d.Period]; ok && !f.FiledOn.IsZero() {
				when = f.FiledOn
			}
			d.Note += " " + r.utilisationNote(e, FYOf(when))
		}
		add(d, true)
		add(Due{ID: "fc6f", Title: "Declare purposes and States or Union territories (one-time)", Form: "Form FC-6F", Regime: "FCRA", Period: "one-time",
			Due: FC6FDue, Basis: basisFC6F, Confirmed: true,
			Note: "Due from every association registered before 22 June 2026, naming the purposes and the States or Union territories it wants to keep its registration for. If this registration was first granted on or after 22 June 2026, record it as filed with \"not applicable\"."}, true)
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

// utilisationNote checks the FCRA renewal minimum against the foreign
// contribution utilised in the two financial years before the year the
// application falls in, as entered on the FCRA tab.
func (r *Register) utilisationNote(e *Entity, applyFY FY) string {
	years := []FY{applyFY - 2, applyFY - 1}
	need := r.Params.FCRARenewalMinUtilised
	head := fmt.Sprintf("Renewal needs at least ₹%s of foreign contribution utilised over the last two financial years (taken here as FY %s and FY %s — check current rules).", need.Grouped(), years[0], years[1])
	var total Paise
	missing := []string{}
	for _, fy := range years {
		if u := e.FCRAYears[fy.String()].Utilised; u != nil {
			total += *u
		} else {
			missing = append(missing, "FY "+fy.String())
		}
	}
	switch {
	case total >= need:
		return head + fmt.Sprintf(" Recorded: ₹%s, at or above the minimum.", total.Grouped())
	case len(missing) > 0:
		return head + " Enter the amount utilised in " + strings.Join(missing, " and ") + " on the FCRA tab: it is not recorded."
	default:
		return head + fmt.Sprintf(" Recorded: ₹%s — BELOW the minimum, so renewal can be refused and the registration cancelled. Take advice now.", total.Grouped())
	}
}

// renewal is the 12AB or 80G application due before the registration runs
// out: a renewal for a regular one, a conversion for a provisional one.
func renewal(reg Registration, id, name, basis string, p Params) (Due, bool) {
	if !reg.Held() {
		return Due{}, false
	}
	d := Due{ID: id + "-renewal", Regime: "Income tax", Period: "valid to " + reg.ValidTo.String(), Basis: basis, Confirmed: true,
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
