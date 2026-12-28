package ngo

import "strings"

// Checklist is a readiness list for one filing. Items are what the owner
// gathers before sitting down to file; they are prompts, not the form itself,
// and every list says to check the current requirements on the portal.
type Checklist struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Basis string `json:"basis"`
	Items []Item `json:"items"`
}

// Item is one line of a checklist. FromFY, when set, is the first financial
// year the line applies to: a rule that started later does not reach back.
type Item struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	FromFY FY     `json:"fromFY,omitempty"`
}

// Checklists are shipped with the tool. The item ids are stable: ticks are
// saved against them.
var Checklists = []Checklist{
	{ID: "fc4", Title: "FCRA annual return (Form FC-4)", Basis: basisFC4, Items: []Item{
		{"receipts", "Foreign contribution received in the year, by donor, from the FCRA account bank statements", 0},
		{"bankstmt", "Statements of the designated FCRA account at SBI, New Delhi Main Branch, and of every utilisation account (Section 17)", 0},
		{"accounts", "Income and expenditure account, receipts and payments account and balance sheet of the foreign contribution, for the year", 0},
		{"ca-cert", "Chartered accountant's certificate on the foreign-contribution accounts", 0},
		{"admin20", "Administrative expenses within the cap of Section 8(1)(b) — see the FCRA tab", 0},
		{"no-transfer", "No foreign contribution transferred to any other person (Section 7, as amended in 2020)", 0},
		{"assets", "Assets created out of foreign contribution during the year, and their location", 0},
		{"keyfunctionaries", "Changes in key functionaries, address or bank account already intimated — check current rules", 0},
		{"nil", "If nothing was received, a nil return is still filed", 0},
		{"dsc", "Chief functionary's digital signature or e-sign ready", 0},
		// FCRA Amendment Rules 2026 (S.O. 3272(E), 22 June 2026): from the FY 2025-26 return, due 31 December 2026.
		{"web", "Website and social media accounts of the association (FC-4 as amended from 22 June 2026)", 2025},
		{"activity", "Detailed report of the activities carried on with foreign contribution (FC-4 as amended from 22 June 2026)", 2025},
		{"udin", "UDIN of the chartered accountant's certificate (FC-4 as amended from 22 June 2026)", 2025},
		{"intermediary", "The original donor behind every contribution received through an intermediary (FC-4 as amended from 22 June 2026)", 2025},
	}},
	{ID: "csr1", Title: "Register to receive CSR funds (Form CSR-1)", Basis: basisCSR1, Items: []Item{
		{"12ab", "Valid Section 12A/12AB registration certificate (section 332 of the 2025 Act)", 0},
		{"80g", "Valid Section 80G approval (section 354 of the 2025 Act)", 0},
		{"pan", "PAN of the entity", 0},
		{"incorp", "Trust deed, society registration certificate or Section 8 licence and incorporation certificate", 0},
		{"officials", "Details of the trustees, members or directors and the chief functionary", 0},
		{"dsc", "Digital signature of the authorised signatory, and a practising professional to certify the form", 0},
		{"track", "Track record of the entity — check current rules for any minimum period", 0},
		{"mca", "Login on the Ministry of Corporate Affairs portal", 0},
	}},
	{ID: "10ab", Title: "Renew or convert 12AB / 80G (Form 105 from 1 April 2026; Form 10AB before)", Basis: basis12AB1961 + "; " + basis80G1961 + "; sections 332 and 354, Income-tax Act, 2025", Items: []Item{
		{"current", "Current 12AB and 80G registration orders and their validity dates", 0},
		{"deed", "Trust deed, memorandum or bye-laws, and any amendments since the last registration", 0},
		{"accounts", "Audited accounts for the years required — check current rules", 0},
		{"activities", "Note on the activities carried on, and evidence that they are genuine", 0},
		{"objects", "Confirmation that the activities follow the objects in the deed", 0},
		{"specified", "Compliance with other laws material to the objects — check current rules", 0},
		{"form10bd", "Statements of donations (Form 10BD; Form 113 from tax year 2026-27) filed for every year required", 0},
		{"dsc", "Digital signature of the authorised signatory", 0},
	}},
	{ID: "10bd", Title: "Statement of donations and donor certificates (Forms 10BD and 10BE to FY 2025-26; Forms 113 and 114 from tax year 2026-27)", Basis: FormsFor(2025).StatementBasis + "; " + FormsFor(2026).StatementBasis, Items: []Item{
		{"complete", "Every donation of the year entered, including corpus and specific grants", 0},
		{"ids", "PAN or other identification for every donor — the statement shows which are missing", 0},
		{"cash", "Cash donations above the Section 80G(5D) limit reviewed with the donor", 0},
		{"anon", "Anonymous donations dealt with separately — check current rules", 0},
		{"csv", "Upload file produced, headers compared with the template on the e-filing portal", 0},
		{"arn", "Acknowledgement number recorded on the calendar after filing", 0},
		{"10be", "Donor certificates (Form 10BE, or Form 114) downloaded and sent to every donor by the due date", 0},
	}},
	{ID: "fc3c", Title: "Renew FCRA registration (Form FC-3C)", Basis: basisFCRAR, Items: []Item{
		{"cert", "Current FCRA registration certificate and its expiry date", 0},
		{"returns", "FC-4 returns filed for every year", 0},
		{"bank", "Designated FCRA account details", 0},
		{"officials", "Details and declarations of the key functionaries", 0},
		{"fee", "Renewal fee — check current rules", 0},
		{"window", "Application made inside the renewal window shown on the calendar", 0},
		{"utilised", "At least ₹10 lakh of foreign contribution utilised in total over the last two financial years (FCRA Amendment Rules 2026, from 22 June 2026) — see the calendar item", 0},
	}},
}

// ChecklistView is a checklist with its ticks for one period.
type ChecklistView struct {
	Checklist
	Period string          `json:"period"`
	Done   map[string]bool `json:"done"`
	Count  int             `json:"count"`
}

// TickKey is how a tick is stored: list|period|item.
func TickKey(list, period, item string) string { return list + "|" + period + "|" + item }

// ChecklistViews returns every checklist with the entity's ticks for a period.
func (e *Entity) ChecklistViews(period string) []ChecklistView {
	out := make([]ChecklistView, 0, len(Checklists))
	for _, c := range Checklists {
		fy, err := ParseFY(strings.TrimPrefix(period, "FY "))
		items := []Item{}
		for _, it := range c.Items {
			if it.FromFY == 0 || err != nil || fy >= it.FromFY {
				items = append(items, it)
			}
		}
		c.Items = items
		v := ChecklistView{Checklist: c, Period: period, Done: map[string]bool{}}
		for _, it := range c.Items {
			if e.Ticks[TickKey(c.ID, period, it.ID)] {
				v.Done[it.ID] = true
				v.Count++
			}
		}
		out = append(out, v)
	}
	return out
}
