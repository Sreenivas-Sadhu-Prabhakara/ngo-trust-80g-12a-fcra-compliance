# NGO / Trust 80G-12A & FCRA Compliance Suite

A free, single-binary compliance suite for Indian NGOs, charitable trusts, societies and Section 8 companies — and the CAs who serve them. Part of [Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/).

Explainer: <https://sreenivas-sadhu-prabhakara.github.io/ngo-trust-80g-12a-fcra-compliance/>

## What it does

- **Statutory calendar per entity.** From the entity's 12AB, 80G and FCRA validity dates it lists Form 10BD and 10BE (31 May), ITR-7, the audit report, FCRA FC-4 (31 December), the Form 10AB renewal or provisional conversion for 12AB and 80G, the FCRA renewal (Form FC-3C) with its window, and CSR-1. Record a filing with its date and acknowledgement to clear an item. Unfiled items stay on the list after their date; an expired registration shows as **lapsed**.
- **Donor register → Form 10BD upload file.** Donors with PAN / Aadhaar / other ID, donations with date, amount, section, type and mode — entered by hand or imported from CSV. For a financial year it rolls donations up by donor + section + type + mode, flags missing or malformed IDs (errors — no file until fixed), cash above the Section 80G(5D) limit and donations in kind (warnings), and writes the CSV.
- **Form 10BE certificates.** One printable certificate per donor, ready once the 10BD is recorded as filed with its acknowledgement number.
- **Section 234G late fee** for a late 10BD, at an editable per-day rate, capped at the donations in the statement.
- **FCRA.** Foreign contribution received in the year (from donations marked foreign, or your own figure) and administrative expenses checked exactly against the Section 8(1)(b) cap.
- **Checklists** for FC-4, CSR-1, Form 10AB, Form 10BD/10BE and FCRA renewal, ticked per entity per year.
- **Many entities in one file**, for a CA with a practice of trusts.

## Who it's for

NGOs, charitable trusts, societies and Section 8 companies in India holding 12AB registration and 80G approval (and, for some, FCRA registration), and the chartered accountants who keep their compliance.

## The named rules it implements

| Rule | Instrument | In the tool |
| --- | --- | --- |
| Registration for a period; renewal applied for at least six months before expiry; provisional converted six months before expiry or within six months of activities starting, whichever is earlier (Form 10AB) | Income-tax Act, 1961, s. 12A(1)(ac), s. 12AB | `renewalLeadMonths`, `provisionalCommenceMonths` |
| Same cycle for 80G approval | Income-tax Act, 1961, first proviso to s. 80G(5) | 80G renewal item |
| Statement of donations (Form 10BD) and donor certificates (Form 10BE) by 31 May after the year | s. 80G(5); Income-tax Rules, 1962, rule 18AB | `due10BD`, 10BD/10BE tabs |
| Late fee per day of default, not more than the amount in respect of which the failure occurred | s. 234G | `lateFeePerDay` (₹200 default — **check current rules**) |
| No deduction for a cash donation above ₹2,000 | s. 80G(5D) | `cashLimit`, 10BD warning |
| Return of income of a trust (ITR-7) | s. 139(4A) | `dueITR7` (31 Oct default — **check current rules**) |
| Audit report (Form 10B / 10BB) | s. 12A(1)(b) | `dueAudit` (30 Sep default — **check current rules**) |
| Annual return in Form FC-4 within nine months of the year end | FCRA 2010, s. 18; FCRA Rules, 2011, rule 17 | `dueFC4` (31 Dec) |
| Certificate for five years; renew within six months before expiry (Form FC-3C) | FCRA 2010, ss. 12(6), 16 | `fcraRenewalWindowMonths`; last safe day `fcraRenewalLeadMonths` (4 — **check current rules**) |
| Administrative expenses not more than 20% of foreign contribution received in a year | FCRA 2010, s. 8(1)(b) (as amended 2020) | `fcraAdminCapPercent`, FCRA tab |
| Designated FCRA account at SBI New Delhi Main Branch; no transfer to another person | FCRA 2010, ss. 17, 7 | FC-4 checklist |
| Entities undertaking CSR activity register in Form CSR-1; must hold 12A and 80G registration | Companies (CSR Policy) Rules, 2014, rule 4 | CSR-1 item and eligibility note |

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

- **New Income-tax Act.** The Income-tax Act, 2025 replaces the 1961 Act from 1 April 2026 and renumbers these provisions. The tool cites the 1961 sections that the catalog entry and existing registration orders use. Confirm the corresponding provision, form and date under the current law.
- **Registration period.** Finance Acts have varied the validity of 12AB/80G registrations for some trusts; the tool does not assume a period — it works from the valid-to date you enter.
- **Form 10BD file layout.** The CSV headers and ID-code numbering follow the e-filing portal's template as we understand it. Compare with the current template before uploading. Foreign-contribution donations are included in 10BD like any other; whether a given receipt belongs there is for you and your CA.
- **Form 10BE.** The official certificate is generated on the e-filing portal after 10BD is filed. The tool's certificates carry the same particulars, for checking and covering letters.
- **Dates marked "check current rules"** (ITR-7, audit report, FCRA last safe renewal day, Section 234G rate) are defaults, not assertions.
- It does **not** file anything, compute tax, application of income or accumulation (Form 10 / 9A), prepare the FC-4, FC-3C or CSR-1 forms themselves, track FCRA quarterly disclosures, prior permission or change intimations, or handle anonymous donations under s. 115BBC beyond flagging donors without ID.
- Ticks in checklists are prompts, not a statement of compliance. This is a planning aid, not legal or tax advice.

MIT licensed.
