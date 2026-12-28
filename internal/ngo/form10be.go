package ngo

import (
	"fmt"
	"strings"
)

// Certificate is the Form 10BE content for one donor for one year: the rows of
// the filed Form 10BD that belong to them.
type Certificate struct {
	Number        string  `json:"number"`
	FY            string  `json:"fy"`
	EntityName    string  `json:"entityName"`
	EntityPAN     string  `json:"entityPan"`
	EntityAddress string  `json:"entityAddress"`
	Approval80G   string  `json:"approval80G"`
	ARN           string  `json:"arn"`     // acknowledgement of the Form 10BD it rests on
	ARNDate       Date    `json:"arnDate"` // the date that statement was filed
	Donor         Donor   `json:"donor"`
	Rows          []BDRow `json:"rows"`
	Total         Paise   `json:"total"`
}

// CertificateSet is every donor's certificate for a year, and whether they may
// be issued yet.
type CertificateSet struct {
	FY            string        `json:"fy"`
	Form          string        `json:"form"`          // Form 10BE, or Form 114 from tax year 2026-27
	StatementForm string        `json:"statementForm"` // the statement it rests on
	Ready         bool          `json:"ready"`
	Blocked       []string      `json:"blocked"`
	Certificates  []Certificate `json:"certificates"`
}

// Certificates groups the year's Form 10BD rows by donor. They are ready only
// once the statement has no errors and has been recorded as filed with its
// acknowledgement number, because a 10BE certificate cites that filing.
func (r *Register) Certificates(e *Entity, fy FY, asOf Date) CertificateSet {
	st := r.Form10BD(e, fy, asOf)
	set := CertificateSet{FY: st.FY, Form: st.CertForm, StatementForm: st.Form, Blocked: []string{}, Certificates: []Certificate{}}
	if st.Errors > 0 {
		set.Blocked = append(set.Blocked, fmt.Sprintf("%s for %s has %d error(s) to fix.", st.Form, st.FY, st.Errors))
	}
	arn, arnDate := "", Date{}
	if st.Filing == nil || st.Filing.Ack == "" {
		set.Blocked = append(set.Blocked, "Record "+st.Form+" for "+st.FY+" as filed, with its acknowledgement number, on the calendar.")
	} else {
		arn, arnDate = st.Filing.Ack, st.Filing.FiledOn
	}
	if e.Reg80G.Number == "" {
		set.Blocked = append(set.Blocked, "Record the entity's Section 80G approval number.")
	}
	set.Ready = len(set.Blocked) == 0

	byDonor := map[string]int{}
	for _, row := range st.Rows {
		i, ok := byDonor[row.DonorID]
		if !ok {
			donor, _ := e.Donor(row.DonorID)
			i = len(set.Certificates)
			byDonor[row.DonorID] = i
			set.Certificates = append(set.Certificates, Certificate{
				Number: fmt.Sprintf("%s/%s/%04d", strings.TrimPrefix(st.CertForm, "Form "), st.FY, i+1), FY: st.FY,
				EntityName: e.Name, EntityPAN: e.PAN, EntityAddress: e.Address, Approval80G: e.Reg80G.Number,
				ARN: arn, ARNDate: arnDate, Donor: donor, Rows: []BDRow{},
			})
		}
		set.Certificates[i].Rows = append(set.Certificates[i].Rows, row)
		set.Certificates[i].Total += row.Amount
	}
	return set
}
