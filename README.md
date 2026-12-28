# NGO / Trust 80G-12A & FCRA Compliance Suite

A free, single-binary compliance suite for Indian NGOs, charitable trusts, societies and Section 8 companies — and the CAs who serve them. Part of [Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/).

Explainer: <https://sreenivas-sadhu-prabhakara.github.io/ngo-trust-80g-12a-fcra-compliance/>

## What it does

- **Statutory calendar per entity.** From the entity's 12AB, 80G and FCRA validity dates it lists the donation statement and certificates (Forms 10BD and 10BE to FY 2025-26, Forms 113 and 114 from tax year 2026-27; 31 May), ITR-7 (31 October for companies and audited entities, 31 July or 31 August for others — see below), the audit report (Form 10B/10BB, Form 112 from tax year 2026-27), FCRA FC-4 (31 December), the renewal or provisional conversion for 12AB and 80G (Form 10AB up to 31 March 2026, Form 105 from 1 April 2026), the FCRA renewal (Form FC-3C) with its window and the ₹10 lakh utilisation check, the one-time FCRA Form FC-6F (by 21 June 2027), and CSR-1. Record a filing with its date and acknowledgement to clear an item. Unfiled items stay on the list after their date; an expired registration shows as **lapsed**.
- **Donor register → donation statement upload file (Form 10BD; Form 113 from tax year 2026-27).** Donors with PAN / Aadhaar / other ID, donations with date, amount, section, type and mode — entered by hand or imported from CSV. For a financial year it rolls donations up by donor + section + type + mode, flags missing or malformed IDs (errors — no file until fixed), cash above the Section 80G(5D) limit and donations in kind (warnings), and writes the CSV.
- **Donor certificates (Form 10BE; Form 114 from tax year 2026-27).** One printable certificate per donor, ready once the statement is recorded as filed with its acknowledgement number.
- **Section 234G late fee** for a late donation statement, at an editable per-day rate, capped at the donations in the statement.
- **FCRA.** Foreign contribution received in the year (from donations marked foreign, or your own figure) and administrative expenses checked exactly against the Section 8(1)(b) cap; the amount utilised each year, checked on the renewal item against the ₹10 lakh two-year minimum.
- **Checklists** for FC-4 (with the lines added from 22 June 2026, from the FY 2025-26 return), CSR-1, the 12AB/80G renewal (Form 105 / 10AB), the donation statement and certificates, and FCRA renewal, ticked per entity per year.
- **Many entities in one file**, for a CA with a practice of trusts.

## Who it's for

NGOs, charitable trusts, societies and Section 8 companies in India holding 12AB registration and 80G approval (and, for some, FCRA registration), and the chartered accountants who keep their compliance.

## The named rules it implements

| Rule | Instrument | In the tool | Source (checked) |
| --- | --- | --- | --- |
| Registration for a period; renewal applied for at least six months before expiry; provisional converted six months before expiry or within six months of activities starting, whichever is earlier | Income-tax Act, 1961, s. 12A(1)(ac), s. 12AB; from 1 April 2026 Income-tax Act, 2025, s. 332 | `renewalLeadMonths`, `provisionalCommenceMonths` | <https://egazette.gov.in/WriteReadData/2025/265620.pdf> (22 Dec 2026) |
| Registration under s. 332 runs ten years where total income before the exemption was not above ₹5 crore in each of the two prior years, else five; s. 354 (old 80G) approval stays five | Income-tax Act, 2025, ss. 332(5), 354(2) | not computed: the tool works from the valid-to date you enter | <https://egazette.gov.in/WriteReadData/2025/265620.pdf> (22 Dec 2026) |
| Same cycle for 80G approval | Income-tax Act, 1961, first proviso to s. 80G(5); 2025 Act, s. 354 | 80G renewal item | as above |
| Renewal/registration application form: Form 10AB up to 31 March 2026, **Form 105 from 1 April 2026** (Form 104 replaces 10A) | Income-tax Rules, 1962 / 2026 | `RenewalForm` in `params.go`, by the date the application is made | <https://www.incometax.gov.in/iec/foportal/sites/default/files/2026-06/Navigator%201.pdf> (22 Dec 2026) |
| Statement of donations and donor certificates by 31 May after the year: Forms 10BD / 10BE to FY 2025-26; **Forms 113 / 114 from tax year 2026-27** | s. 80G(5) and rule 18AB (1961/1962); s. 354(1) and rule 190(6), (8) (2025/2026) | `due10BD`, `FormsFor` in `params.go` | <https://www.incometax.gov.in/iec/foportal/newformpage/forms/form113-114-faqs> (22 Dec 2026) |
| Late fee per day of default, not more than the amount in respect of which the failure occurred | s. 234G (1961 Act) | `lateFeePerDay` (₹200 default — **check current rules**) | not re-checked in the 2026 update |
| No deduction for a cash donation above ₹2,000 | s. 80G(5D) | `cashLimit`, statement warning | not re-checked in the 2026 update |
| Return of income (ITR-7): **31 October** for any company (so every Section 8 company) and any entity whose accounts must be audited; **31 August** for an unaudited entity with business or professional income, from FY 2025-26 (31 July before); **31 July** for any other unaudited entity (the Budget papers say 31 August for trusts, the enacted table does not — confirm with your CA); 30 November with international or specified domestic transactions (not computed) | Explanation 2 to s. 139(1), 1961 Act, as substituted by the Finance Act 2026; s. 263(1)(c), 2025 Act; s. 139(4A) / s. 349 | `dueITR7`, `dueITR7NoAuditBusiness`, `dueITR7NoAudit`; `ITR7Due` in `params.go` picks one by the entity's audit, business-income and legal-form fields and the year | <https://taxguru.in/?p=1060967>, <https://www.indiabudget.gov.in/doc/Finance_Bill.pdf> (22 Dec 2026) |
| FY 2025-26 only: return of a company or audited entity extended from 31 October to **21 November 2026**, audit report from 30 September to **21 October 2026** (shown from 28 September 2026, the circular's date) | CBDT Circular 07/2026, for Sl. No. 2 of the table below Explanation 2 to s. 139(1) | `Circular072026*` in `params.go` | <https://www.incometax.gov.in/iec/foportal/latest-news/11961>, <https://taxguru.in/?p=1060967> (29 Dec 2026) |
| Audit report: Form 10B / 10BB to FY 2025-26; **Form 112 from tax year 2026-27** | s. 12A(1)(b) (1961 Act); s. 348 (2025 Act) | `dueAudit` (30 Sep default — **check current rules**), `FormsFor` | <https://taxguru.in/income-tax/old-vs-new-income-tax-forms-mapping-commonly-used-form.html> (22 Dec 2026) |
| Annual return in Form FC-4 within nine months of the year end; from 22 June 2026 it also asks for website and social media, a detailed activity report, the UDIN on the CA certificate and the original donor behind an intermediary | FCRA 2010, s. 18; FCRA Rules, 2011, rule 17; FCRA (Amendment) Rules, 2026, S.O. 3272(E) | `dueFC4` (31 Dec); FC-4 checklist lines from FY 2025-26 | <https://prsindia.org/files/bills_acts/bills_parliament/2026/FCRA_2026_Rules_and_Regulations_Review.pdf> (22 Dec 2026) |
| Certificate for five years; renew within six months before expiry (Form FC-3C) | FCRA 2010, ss. 12(6), 16 | `fcraRenewalWindowMonths`; last safe day `fcraRenewalLeadMonths` (4 — **check current rules**) | <https://righttoinformation.wiki/fcra-amendment-rules-2026-ngo-renewal-compliance> (22 Dec 2026) |
| Renewal needs at least ₹10 lakh of foreign contribution utilised in total over the last two financial years (applications from 22 June 2026) | FCRA (Amendment) Rules, 2026, S.O. 3272(E) | `fcraRenewalMinUtilised`; renewal item on the calendar | PRS review above; <https://www.azbpartners.com/wp-content/uploads/2026/07/AZB-Update-FCRA-Amendment-Rules-2026-July-06-2026.pdf> (22 Dec 2026) |
| One-time Form FC-6F naming purposes and States/UTs, by 21 June 2027, for every association registered before 22 June 2026 | FCRA (Amendment) Rules, 2026, S.O. 3272(E) | `FC6FDue` in `params.go`; calendar item | as above |
| Administrative expenses not more than 20% of foreign contribution received in a year | FCRA 2010, s. 8(1)(b) (as amended 2020) | `fcraAdminCapPercent`, FCRA tab | <https://righttoinformation.wiki/fcra-amendment-rules-2026-ngo-renewal-compliance> (22 Dec 2026) |
| Designated FCRA account at SBI New Delhi Main Branch; no transfer to another person | FCRA 2010, ss. 17, 7 | FC-4 checklist | not re-checked in the 2026 update |
| Entities undertaking CSR activity register in Form CSR-1; must hold 12A and 80G registration | Companies (CSR Policy) Rules, 2014, rule 4 | CSR-1 item and eligibility note | not re-checked in the 2026 update |

The law-change dates (`NewIncomeTaxActFrom`, `ITR7BusinessDateFrom`, `FCRARules2026From`, `FC6FDue`) and the form names sit in `internal/ngo/params.go` with their sources. Entries for earlier years keep the earlier rule: FY 2025-26 still shows Forms 10BD, 10BE and 10B/10BB, and a renewal recorded as filed before 1 April 2026 stays on Form 10AB.

Every date and rate is a parameter in `internal/ngo/params.go`, editable under **Dates & rates**.

## Install and run

Go 1.25 or later; standard library only.

```sh
go build -o ngo-compliance .
./ngo-compliance                                  # open http://127.0.0.1:8080/
./ngo-compliance -addr 127.0.0.1:8137 -data ~/clients/ngo.json
go test ./...
```

Data lives in one JSON file (`-data`, default `./ngo-trust-80g-12a-fcra-compliance-data.json`), written atomically with owner-only permissions. The tool binds to loopback and makes no outbound network call.

Donation import CSV (header row required; `id code` 1 = PAN, 2 = Aadhaar, … as in the interface):

```
date,donor name,donor address,id code,id number,amount,section,type,mode,receipt,foreign
2025-06-01,Ravi Kumar,Mysuru,1,ABCPK1234L,"5,000",80G,others,electronic,R1,
2025-10-01,Global Fund,London,3,UK-77,1000000,80G,specific,electronic,R5,yes
```

Layout: `main.go` / `server.go` (stdlib `net/http` JSON API + embedded `web/`), `store.go` (one JSON file), `internal/ngo/` (pure rules + tests), `docs/` (Pages explainer).

## Scope and accuracy

What it does **not** do, and calls made while building it:

- **New Income-tax Act.** The Income-tax Act, 2025 replaces the 1961 Act from 1 April 2026 (tax year 2026-27 onwards). The tool names the 2025 Act forms and sections where they apply (Forms 105, 112, 113, 114; ss. 332, 348, 349, 354) and the 1961 ones for earlier years. Not checked: the return form's name for tax year 2026-27, the 2025 Act provisions that replace s. 234G and s. 80G(5D), and which form number the portal took for the FY 2025-26 donation statement (the tool assumes Form 10BD).
- **Registration period.** Under s. 332(5) of the 2025 Act a registration runs ten years for a trust whose income before the exemption was not above ₹5 crore in each of the two years before applying, five otherwise; the 80G-type approval under s. 354 stays five. The tool does not assume a period — it works from the valid-to date you enter, so enter the two expiry dates separately.
- **Donation statement file layout.** The CSV headers, ID-code numbering and section codes follow the Form 10BD template as we understand it — this is the tool's own working layout. From tax year 2026-27 the statement is Form 113, whose template was not checked: the tool says so on the statement. Compare with the current template before uploading. Foreign-contribution donations are included in 10BD like any other; whether a given receipt belongs there is for you and your CA.
- **Donor certificates.** The official certificate (Form 10BE, or Form 114) is generated on the e-filing portal after the statement is filed. The tool's certificates carry the same particulars, for checking and covering letters.
- **Dates marked "check current rules"** (ITR-7 of an unaudited entity without business income, audit report, FCRA last safe renewal day, Section 234G rate) are defaults, not assertions. Which two years count for the FCRA ₹10 lakh test is the tool's reading (the two financial years before the one the application falls in).
- **Settings saved before the update of 28 December 2026.** One ITR-7 date then applied to every entity. It now applies only to companies and audited entities; if your saved date is not 31 October, the **Dates & rates** tab says so and offers 31 October in one click.
- It does **not** file anything, compute tax, application of income or accumulation (Form 10 / 9A), prepare the FC-4, FC-3C or CSR-1 forms themselves, track FCRA quarterly disclosures, prior permission or change intimations, or handle anonymous donations under s. 115BBC beyond flagging donors without ID.
- Ticks in checklists are prompts, not a statement of compliance. This is a planning aid, not legal or tax advice.

MIT licensed.
