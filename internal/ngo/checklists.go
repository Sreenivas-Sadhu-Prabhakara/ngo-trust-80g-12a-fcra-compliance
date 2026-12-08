package ngo

// Checklist is a readiness list for one filing. Items are what the owner
// gathers before sitting down to file; they are prompts, not the form itself,
// and every list says to check the current requirements on the portal.
type Checklist struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Basis string `json:"basis"`
	Items []Item `json:"items"`
}

// Item is one line of a checklist.
type Item struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Checklists are shipped with the tool. The item ids are stable: ticks are
// saved against them.
var Checklists = []Checklist{
	{ID: "fc4", Title: "FCRA annual return (Form FC-4)", Basis: basisFC4, Items: []Item{
		{"receipts", "Foreign contribution received in the year, by donor, from the FCRA account bank statements"},
		{"bankstmt", "Statements of the designated FCRA account at SBI, New Delhi Main Branch, and of every utilisation account (Section 17)"},
		{"accounts", "Income and expenditure account, receipts and payments account and balance sheet of the foreign contribution, for the year"},
		{"ca-cert", "Chartered accountant's certificate on the foreign-contribution accounts"},
		{"admin20", "Administrative expenses within the cap of Section 8(1)(b) — see the FCRA tab"},
		{"no-transfer", "No foreign contribution transferred to any other person (Section 7, as amended in 2020)"},
		{"assets", "Assets created out of foreign contribution during the year, and their location"},
		{"keyfunctionaries", "Changes in key functionaries, address or bank account already intimated — check current rules"},
		{"nil", "If nothing was received, a nil return is still filed"},
		{"dsc", "Chief functionary's digital signature or e-sign ready"},
	}},
	{ID: "csr1", Title: "Register to receive CSR funds (Form CSR-1)", Basis: basisCSR1, Items: []Item{
		{"12ab", "Valid Section 12A/12AB registration certificate"},
		{"80g", "Valid Section 80G approval"},
		{"pan", "PAN of the entity"},
		{"incorp", "Trust deed, society registration certificate or Section 8 licence and incorporation certificate"},
		{"officials", "Details of the trustees, members or directors and the chief functionary"},
		{"dsc", "Digital signature of the authorised signatory, and a practising professional to certify the form"},
		{"track", "Track record of the entity — check current rules for any minimum period"},
		{"mca", "Login on the Ministry of Corporate Affairs portal"},
	}},
	{ID: "10ab", Title: "Renew or convert 12AB / 80G (Form 10AB)", Basis: basis12AB + "; " + basis80G, Items: []Item{
		{"current", "Current 12AB and 80G registration orders and their validity dates"},
		{"deed", "Trust deed, memorandum or bye-laws, and any amendments since the last registration"},
		{"accounts", "Audited accounts for the years required — check current rules"},
		{"activities", "Note on the activities carried on, and evidence that they are genuine"},
		{"objects", "Confirmation that the activities follow the objects in the deed"},
		{"specified", "Compliance with other laws material to the objects — check current rules"},
		{"form10bd", "Form 10BD statements filed for every year required"},
		{"dsc", "Digital signature of the authorised signatory"},
	}},
	{ID: "10bd", Title: "Statement of donations (Form 10BD) and certificates (Form 10BE)", Basis: basis10BD, Items: []Item{
		{"complete", "Every donation of the year entered, including corpus and specific grants"},
		{"ids", "PAN or other identification for every donor — the statement shows which are missing"},
		{"cash", "Cash donations above the Section 80G(5D) limit reviewed with the donor"},
		{"anon", "Anonymous donations dealt with separately — check current rules"},
		{"csv", "Upload file produced, headers compared with the template on the e-filing portal"},
		{"arn", "Acknowledgement number recorded on the calendar after filing"},
		{"10be", "Form 10BE downloaded and sent to every donor by the due date"},
	}},
	{ID: "fc3c", Title: "Renew FCRA registration (Form FC-3C)", Basis: basisFCRAR, Items: []Item{
		{"cert", "Current FCRA registration certificate and its expiry date"},
		{"returns", "FC-4 returns filed for every year"},
		{"bank", "Designated FCRA account details"},
		{"officials", "Details and declarations of the key functionaries"},
		{"fee", "Renewal fee — check current rules"},
		{"window", "Application made inside the renewal window shown on the calendar"},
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
