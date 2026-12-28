package ngo

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Kind is the legal form of the entity.
type Kind string

const (
	Trust     Kind = "trust"
	Society   Kind = "society"
	Section8  Kind = "section8"
	OtherKind Kind = "other"
)

// Registration is one registration or approval with a validity period: 12AB,
// 80G or the FCRA certificate.
type Registration struct {
	Number      string `json:"number"`
	ValidFrom   Date   `json:"validFrom"`
	ValidTo     Date   `json:"validTo"`
	Provisional bool   `json:"provisional"`
	// When activities started — only matters for a provisional registration.
	CommencedOn Date `json:"commencedOn"`
}

// Held means a number and an expiry date have been recorded.
func (r Registration) Held() bool { return strings.TrimSpace(r.Number) != "" && !r.ValidTo.IsZero() }

// ValidOn is true when d falls inside the recorded period.
func (r Registration) ValidOn(d Date) bool {
	return r.Held() && (r.ValidFrom.IsZero() || !d.Before(r.ValidFrom)) && !r.ValidTo.Before(d)
}

func (r Registration) validate(name string) error {
	if strings.TrimSpace(r.Number) == "" {
		return nil
	}
	if r.ValidTo.IsZero() {
		return fmt.Errorf("%s: a registration number was given without the date it is valid to", name)
	}
	if !r.ValidFrom.IsZero() && r.ValidTo.Before(r.ValidFrom) {
		return fmt.Errorf("%s: valid-to %s is before valid-from %s", name, r.ValidTo, r.ValidFrom)
	}
	return nil
}

// CSR records the entity's CSR-1 registration.
type CSR struct {
	Wanted       bool   `json:"wanted"`
	Number       string `json:"number"`
	RegisteredOn Date   `json:"registeredOn"`
}

// Filing records that one calendar item was done.
type Filing struct {
	FiledOn Date   `json:"filedOn"`
	Ack     string `json:"ack"`
}

// FCRAYear is what the owner enters for one year's foreign contribution.
type FCRAYear struct {
	Received Paise `json:"received"` // nil means use the donations recorded
	Admin    Paise `json:"admin"`
	// Foreign contribution utilised in the year, for the renewal minimum of the
	// FCRA Amendment Rules 2026. nil means not entered, which is not nil spent.
	Utilised *Paise `json:"utilised,omitempty"`
}

// Entity is one NGO, trust, society or Section 8 company. A CA keeps one per
// client in the same file.
type Entity struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Kind          Kind         `json:"kind"`
	PAN           string       `json:"pan"`
	Address       string       `json:"address"`
	Reg12AB       Registration `json:"reg12AB"`
	Reg80G        Registration `json:"reg80G"`
	FCRA          Registration `json:"fcra"`
	AuditRequired bool         `json:"auditRequired"`
	// Income from business or profession: an unaudited entity with it files
	// its return by a later date (see Params.ITR7Due).
	BusinessIncome bool                `json:"businessIncome"`
	CSR            CSR                 `json:"csr"`
	Donors         []Donor             `json:"donors"`
	Donations      []Donation          `json:"donations"`
	Filings        map[string]Filing   `json:"filings"`
	Ticks          map[string]bool     `json:"ticks"`
	FCRAYears      map[string]FCRAYear `json:"fcraYears"`
}

// Register is the whole data file.
type Register struct {
	Params   Params   `json:"params"`
	Entities []Entity `json:"entities"`
}

// New is an empty register with the shipped parameters.
func New() *Register { return &Register{Params: DefaultParams(), Entities: []Entity{}} }

// Normalise fills anything a hand-edited or older file left out.
func (r *Register) Normalise() {
	if r.Params == (Params{}) || r.Params.Validate() != nil {
		r.Params = DefaultParams()
	}
	if r.Entities == nil {
		r.Entities = []Entity{}
	}
	for i := range r.Entities {
		r.Entities[i].normalise()
	}
}

func (e *Entity) normalise() {
	if e.Donors == nil {
		e.Donors = []Donor{}
	}
	if e.Donations == nil {
		e.Donations = []Donation{}
	}
	if e.Filings == nil {
		e.Filings = map[string]Filing{}
	}
	if e.Ticks == nil {
		e.Ticks = map[string]bool{}
	}
	if e.FCRAYears == nil {
		e.FCRAYears = map[string]FCRAYear{}
	}
	if e.Kind == "" {
		e.Kind = Trust
	}
}

var panPattern = regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`)

// ValidPAN checks the shape of a PAN: five letters, four digits, a letter.
func ValidPAN(s string) bool { return panPattern.MatchString(s) }

// ErrNotFound is returned when an id names nothing.
var ErrNotFound = errors.New("not found")

// NewID is a short random identifier.
func NewID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	return hex.EncodeToString(b[:])
}

// Find returns the entity with the id.
func (r *Register) Find(id string) (*Entity, error) {
	for i := range r.Entities {
		if r.Entities[i].ID == id {
			return &r.Entities[i], nil
		}
	}
	return nil, fmt.Errorf("entity %q: %w", id, ErrNotFound)
}

// PutEntity adds a new entity or updates the profile of an existing one. The
// donors, donations, filings and ticks of an existing entity are kept: they are
// edited through their own calls, never by a profile save.
func (r *Register) PutEntity(in Entity) (Entity, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.PAN = strings.ToUpper(strings.TrimSpace(in.PAN))
	if in.Name == "" {
		return Entity{}, fmt.Errorf("the entity needs a name")
	}
	if in.PAN != "" && !ValidPAN(in.PAN) {
		return Entity{}, fmt.Errorf("PAN %q is not five letters, four digits and a letter", in.PAN)
	}
	switch in.Kind {
	case Trust, Society, Section8, OtherKind:
	case "":
		in.Kind = Trust
	default:
		return Entity{}, fmt.Errorf("kind %q is not trust, society, section8 or other", in.Kind)
	}
	for name, reg := range map[string]Registration{"12AB": in.Reg12AB, "80G": in.Reg80G, "FCRA": in.FCRA} {
		if err := reg.validate(name); err != nil {
			return Entity{}, err
		}
	}
	in.FCRA.Provisional = false // FCRA has no provisional registration in this model

	if in.ID != "" {
		if existing, err := r.Find(in.ID); err == nil {
			in.Donors, in.Donations = existing.Donors, existing.Donations
			in.Filings, in.Ticks, in.FCRAYears = existing.Filings, existing.Ticks, existing.FCRAYears
			*existing = in
			existing.normalise()
			return *existing, nil
		}
	} else {
		in.ID = NewID()
	}
	in.Donors, in.Donations, in.Filings, in.Ticks, in.FCRAYears = nil, nil, nil, nil, nil
	in.normalise()
	r.Entities = append(r.Entities, in)
	return in, nil
}

// DeleteEntity removes an entity and everything recorded against it.
func (r *Register) DeleteEntity(id string) error {
	for i := range r.Entities {
		if r.Entities[i].ID == id {
			r.Entities = append(r.Entities[:i], r.Entities[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("entity %q: %w", id, ErrNotFound)
}

// SetFiling marks a calendar item filed, or clears it when FiledOn is zero.
func (e *Entity) SetFiling(key string, f Filing) error {
	if !strings.Contains(key, "|") {
		return fmt.Errorf("%q is not a calendar item key", key)
	}
	if f.FiledOn.IsZero() {
		delete(e.Filings, key)
		return nil
	}
	f.Ack = strings.TrimSpace(f.Ack)
	e.Filings[key] = f
	return nil
}

// SetTick records one checklist item done or not done.
func (e *Entity) SetTick(key string, done bool) error {
	if strings.Count(key, "|") != 2 {
		return fmt.Errorf("%q is not a checklist item key", key)
	}
	if done {
		e.Ticks[key] = true
	} else {
		delete(e.Ticks, key)
	}
	return nil
}
