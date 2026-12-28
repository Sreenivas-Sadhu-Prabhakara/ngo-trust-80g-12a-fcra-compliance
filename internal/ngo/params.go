package ngo

import (
	"fmt"
	"time"
)

// Params are every date, period and rate the tool uses, in one place. Each one
// is editable in the interface. The ones marked "check current rules" are
// defaults we could not pin to a named provision with confidence, or that
// change often enough that the owner must confirm them each year.
type Params struct {
	// Section 12A(1)(ac) and the first proviso to Section 80G(5), Income-tax
	// Act, 1961; sections 332 and 354 of the Income-tax Act, 2025 from 1 April
	// 2026: a regular registration or approval is renewed by an application
	// made at least six months before it expires.
	RenewalLeadMonths int `json:"renewalLeadMonths"`
	// A provisional registration is converted by an application made six
	// months before it expires or within six months of activities starting,
	// whichever is earlier.
	ProvisionalCommenceMonths int `json:"provisionalCommenceMonths"`

	// Rule 18AB, Income-tax Rules, 1962: Form 10BD statement and Form 10BE
	// certificates by 31 May after the financial year. Rule 190(6) and 190(8),
	// Income-tax Rules, 2026: the same 31 May for Forms 113 and 114.
	Due10BD MonthDay `json:"due10BD"`
	// Return of income (ITR-7) of a company (so every Section 8 company) and
	// of any entity whose accounts must be audited: 31 October. Explanation 2
	// to section 139(1), 1961 Act, as substituted by the Finance Act 2026;
	// the same table is in section 263(1)(c) of the 2025 Act.
	DueITR7 MonthDay `json:"dueITR7"`
	// Return of an unaudited entity with income from business or profession:
	// 31 August from FY 2025-26 (ITR7BusinessDateFrom); 31 July before that.
	DueITR7NoAuditBusiness MonthDay `json:"dueITR7NoAuditBusiness"`
	// Return of any other unaudited entity: 31 July. The Budget papers say 31
	// August is meant for trusts too, but the enacted table does not name
	// them — check current rules with your CA.
	DueITR7NoAudit MonthDay `json:"dueITR7NoAudit"`
	// Audit report (Form 10B / 10BB) — check current rules.
	DueAudit MonthDay `json:"dueAudit"`
	// Rule 17, Foreign Contribution (Regulation) Rules, 2011: annual return
	// within nine months of the end of the financial year, i.e. 31 December.
	DueFC4 MonthDay `json:"dueFC4"`

	// Section 234G late fee per day for Form 10BD — check current rules.
	LateFeePerDay Paise `json:"lateFeePerDay"`
	// Section 80G(5D): a cash donation above this earns the donor no
	// deduction.
	CashLimit Paise `json:"cashLimit"`

	// Section 16(1), FCRA 2010: renew within six months before expiry.
	FCRARenewalWindowMonths int `json:"fcraRenewalWindowMonths"`
	// The last safe day to apply, in months before expiry — check current
	// rules.
	FCRARenewalLeadMonths int `json:"fcraRenewalLeadMonths"`
	// Section 8(1)(b), FCRA 2010 as amended in 2020: administrative expenses
	// not more than twenty per cent of the contribution received in a year.
	FCRAAdminCapPercent int `json:"fcraAdminCapPercent"`
	// FCRA Amendment Rules 2026 (S.O. 3272(E), from 22 June 2026): renewal
	// needs at least this much foreign contribution utilised in total over the
	// last two financial years.
	FCRARenewalMinUtilised Paise `json:"fcraRenewalMinUtilised"`

	// How close a due date must be to turn amber. The tool's own convention.
	DueSoonDays int `json:"dueSoonDays"`
}

// DefaultParams are the shipped values. See the docs for the basis of each.
func DefaultParams() Params {
	return Params{
		RenewalLeadMonths:         6,
		ProvisionalCommenceMonths: 6,
		Due10BD:                   MonthDay{5, 31},
		DueITR7:                   MonthDay{10, 31},
		DueITR7NoAuditBusiness:    MonthDay{8, 31},
		DueITR7NoAudit:            MonthDay{7, 31},
		DueAudit:                  MonthDay{9, 30},
		DueFC4:                    MonthDay{12, 31},
		LateFeePerDay:             200_00,
		CashLimit:                 2000_00,
		FCRARenewalWindowMonths:   6,
		FCRARenewalLeadMonths:     4,
		FCRAAdminCapPercent:       20,
		FCRARenewalMinUtilised:    10_00_000_00,
		DueSoonDays:               30,
	}
}

// Validate refuses values that would make the calendar meaningless.
func (p Params) Validate() error {
	for name, md := range map[string]MonthDay{"Form 10BD due date": p.Due10BD, "ITR-7 due date (audited or company)": p.DueITR7, "ITR-7 due date (unaudited, business income)": p.DueITR7NoAuditBusiness, "ITR-7 due date (unaudited)": p.DueITR7NoAudit, "audit report due date": p.DueAudit, "FC-4 due date": p.DueFC4} {
		if err := md.Validate(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	for name, v := range map[string]int{"renewal lead": p.RenewalLeadMonths, "provisional conversion": p.ProvisionalCommenceMonths, "FCRA renewal window": p.FCRARenewalWindowMonths, "FCRA renewal lead": p.FCRARenewalLeadMonths} {
		if v < 0 || v > 24 {
			return fmt.Errorf("%s must be 0 to 24 months, not %d", name, v)
		}
	}
	if p.FCRARenewalLeadMonths > p.FCRARenewalWindowMonths {
		return fmt.Errorf("the FCRA renewal lead (%d months) cannot be longer than the window (%d months)", p.FCRARenewalLeadMonths, p.FCRARenewalWindowMonths)
	}
	if p.FCRAAdminCapPercent < 1 || p.FCRAAdminCapPercent > 100 {
		return fmt.Errorf("the FCRA administrative cap must be 1 to 100 per cent")
	}
	if p.LateFeePerDay < 0 || p.LateFeePerDay > 1_000_000_00 || p.CashLimit < 0 || p.CashLimit > 1_000_000_00 {
		return fmt.Errorf("the late fee and cash limit must be between nil and ₹10,00,000")
	}
	if p.FCRARenewalMinUtilised < 1 || p.FCRARenewalMinUtilised > 1_000_000_000_00 {
		return fmt.Errorf("the FCRA renewal utilisation minimum must be more than nil and at most ₹100,00,00,000")
	}
	if p.DueSoonDays < 0 || p.DueSoonDays > 366 {
		return fmt.Errorf("the due-soon window must be 0 to 366 days")
	}
	return nil
}

// Rules fixed by law, with the day each starts. They are not owner-editable:
// they decide which law, form or check applies, not a figure.
var (
	// The Income-tax Act, 2025 and Income-tax Rules, 2026 apply from 1 April
	// 2026: tax year 2026-27 onwards, and any application made from that day.
	// Form map: https://www.incometax.gov.in/iec/foportal/sites/default/files/2026-06/Navigator%201.pdf
	NewIncomeTaxActFrom = On(2026, time.April, 1)
	// Finance Act 2026 (Explanation 2 to section 139(1)): 31 August for an
	// unaudited assessee with business income, from FY 2025-26 (AY 2026-27).
	ITR7BusinessDateFrom = FY(2025)
	// Foreign Contribution (Regulation) Amendment Rules, 2026, S.O. 3272(E),
	// in force 22 June 2026: FC-6F, the renewal utilisation minimum and the
	// longer FC-4. https://prsindia.org/files/bills_acts/bills_parliament/2026/FCRA_2026_Rules_and_Regulations_Review.pdf
	FCRARules2026From = On(2026, time.June, 22)
	// One-time FC-6F intimation by associations registered before that day.
	FC6FDue = On(2027, time.June, 21)
	// CBDT Circular 07/2026 of 28 September 2026 extended AY 2026-27 (FY
	// 2025-26) dates for Sl. No. 2 of the table below Explanation 2 to section
	// 139(1) — companies and assessees whose accounts must be audited: return
	// 31 October to 21 November 2026, audit report 30 September to 21 October
	// 2026. https://www.incometax.gov.in/iec/foportal/latest-news/11961 ;
	// table: https://taxguru.in/?p=1060967
	Circular072026On    = On(2026, time.September, 28)
	Circular072026ITR   = On(2026, time.November, 21)
	Circular072026Audit = On(2026, time.October, 21)
)

const circular072026 = "extended by CBDT Circular 07/2026 of 28 September 2026"

// newAct reports whether a financial year is a tax year under the 2025 Act.
func newAct(fy FY) bool { return !fy.Start().Before(NewIncomeTaxActFrom) }

// IncomeTaxForms are the form names and bases for one financial year's
// income-tax filings. The 1961 names stay for FY 2025-26 and earlier.
type IncomeTaxForms struct {
	Statement, Certificate, Audit                 string
	StatementBasis, AuditBasis, ReturnBasis, Note string
	LateFeeNote                                   string
	LateFeeName                                   string // how the statement screen names the fee
}

func FormsFor(fy FY) IncomeTaxForms {
	if newAct(fy) {
		return IncomeTaxForms{
			Statement: "Form 113", Certificate: "Form 114", Audit: "Form 112",
			StatementBasis: "Section 354(1), Income-tax Act, 2025; rule 190(6) and (8), Income-tax Rules, 2026",
			AuditBasis:     "Section 348, Income-tax Act, 2025 (Form 112 replaces 10B and 10BB) — due date: check current rules",
			ReturnBasis:    "Sections 263(1)(c) and 349, Income-tax Act, 2025",
			Note:           "Tax year " + fy.String() + " falls under the Income-tax Act, 2025: confirm the return form's name on the portal.",
			LateFeeNote:    "Late fee for each day of default: Section 234G under the 1961 Act; the 2025 Act's provision and rate were not checked — check current rules.",
			LateFeeName:    "late fee (at the Section 234G rate of the 1961 Act; the 2025 Act provision was not checked)",
		}
	}
	return IncomeTaxForms{
		Statement: "Form 10BD", Certificate: "Form 10BE", Audit: "Form 10B / 10BB",
		StatementBasis: "Section 80G(5) and Rule 18AB, Income-tax Rules, 1962",
		AuditBasis:     "Section 12A(1)(b) — form and due date: check current rules",
		ReturnBasis:    "Section 139(4A) and Explanation 2 to section 139(1), Income-tax Act, 1961",
		LateFeeNote:    "Late fee under Section 234G for each day of default — check current rules.",
		LateFeeName:    "Section 234G fee",
	}
}

// RenewalForm is the form for a 12AB/80G renewal or conversion applied for on
// the day given: Form 10AB up to 31 March 2026, Form 105 from 1 April 2026.
func RenewalForm(applied Date) (form, basis12AB, basis80G string) {
	if !applied.Before(NewIncomeTaxActFrom) {
		return "Form 105", "Section 332, Income-tax Act, 2025 (was 12A/12AB; Form 105 replaces 10AB)", "Section 354, Income-tax Act, 2025 (was 80G(5); Form 105 replaces 10AB)"
	}
	return "Form 10AB", basis12AB1961, basis80G1961
}

// ITR7Due is the return due date for the entity's financial year, the rule it
// comes from, and whether that rule is settled.
func (p Params) ITR7Due(e *Entity, fy FY) (due Date, rule string, settled bool) {
	switch {
	case e.Kind == Section8 || e.AuditRequired:
		return p.DueITR7.After(fy), "company, or accounts that must be audited", true
	case e.BusinessIncome && fy >= ITR7BusinessDateFrom:
		return p.DueITR7NoAuditBusiness.After(fy), "not audited, with business or professional income", true
	case fy >= ITR7BusinessDateFrom:
		return p.DueITR7NoAudit.After(fy), "not audited, no business income — the Budget papers say 31 August for trusts, but the enacted table does not name them: confirm with your CA before relying on it", false
	default:
		return p.DueITR7NoAudit.After(fy), "not audited", true
	}
}
