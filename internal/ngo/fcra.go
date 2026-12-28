package ngo

// FCRASummary is one year's foreign-contribution position.
type FCRASummary struct {
	FY string `json:"fy"`
	// RecordedReceipts adds up the donations marked foreign in the register.
	RecordedReceipts Paise `json:"recordedReceipts"`
	RecordedCount    int   `json:"recordedCount"`
	// Received is the figure the check uses: the owner's own entry if they made
	// one, otherwise the recorded receipts.
	Received   Paise  `json:"received"`
	Admin      Paise  `json:"admin"`
	Utilised   *Paise `json:"utilised,omitempty"` // as entered; nil when not entered
	CapPercent int    `json:"capPercent"`
	Cap        Paise  `json:"cap"`
	Within     bool   `json:"within"`
	Headroom   Paise  `json:"headroom"` // negative when over the cap
	// AdminShareBasisPoints is admin over received, in hundredths of a per cent.
	AdminShareBasisPoints int64 `json:"adminShareBasisPoints"`
}

// FCRA works out the Section 8(1)(b) administrative-expense position for a
// year. The comparison is exact: admin × 100 against received × cap.
func (r *Register) FCRA(e *Entity, fy FY) FCRASummary {
	s := FCRASummary{FY: fy.String(), CapPercent: r.Params.FCRAAdminCapPercent}
	for _, d := range e.Donations {
		if d.Foreign && fy.Contains(d.Date) {
			s.RecordedReceipts += d.Amount
			s.RecordedCount++
		}
	}
	entered := e.FCRAYears[fy.String()]
	s.Received = s.RecordedReceipts
	if entered.Received > 0 {
		s.Received = entered.Received
	}
	s.Admin = entered.Admin
	s.Utilised = entered.Utilised
	s.Cap = s.Received.Percent(s.CapPercent)
	s.Within = int64(s.Admin)*100 <= int64(s.Received)*int64(s.CapPercent)
	s.Headroom = s.Cap - s.Admin
	if s.Received > 0 {
		s.AdminShareBasisPoints = int64(s.Admin) * 10000 / int64(s.Received)
	}
	return s
}
