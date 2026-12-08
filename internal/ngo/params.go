package ngo

import "fmt"

// Params are every date, period and rate the tool uses, in one place. Each one
// is editable in the interface. The ones marked "check current rules" are
// defaults we could not pin to a named provision with confidence, or that
// change often enough that the owner must confirm them each year.
type Params struct {
	// Section 12A(1)(ac) and the first proviso to Section 80G(5), Income-tax
	// Act, 1961: a regular registration or approval is renewed by an
	// application made at least six months before it expires.
	RenewalLeadMonths int `json:"renewalLeadMonths"`
	// A provisional registration is converted by an application made six
	// months before it expires or within six months of activities starting,
	// whichever is earlier.
	ProvisionalCommenceMonths int `json:"provisionalCommenceMonths"`

	// Rule 18AB, Income-tax Rules, 1962: Form 10BD statement and Form 10BE
	// certificates by 31 May after the financial year.
	Due10BD MonthDay `json:"due10BD"`
	// Return of income in ITR-7 — check current rules.
	DueITR7 MonthDay `json:"dueITR7"`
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
		DueAudit:                  MonthDay{9, 30},
		DueFC4:                    MonthDay{12, 31},
		LateFeePerDay:             200_00,
		CashLimit:                 2000_00,
		FCRARenewalWindowMonths:   6,
		FCRARenewalLeadMonths:     4,
		FCRAAdminCapPercent:       20,
		DueSoonDays:               30,
	}
}

// Validate refuses values that would make the calendar meaningless.
func (p Params) Validate() error {
	for name, md := range map[string]MonthDay{"Form 10BD due date": p.Due10BD, "ITR-7 due date": p.DueITR7, "audit report due date": p.DueAudit, "FC-4 due date": p.DueFC4} {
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
	if p.DueSoonDays < 0 || p.DueSoonDays > 366 {
		return fmt.Errorf("the due-soon window must be 0 to 366 days")
	}
	return nil
}
