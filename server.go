package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/sreenivas-sadhu-prabhakara/ngo-trust-80g-12a-fcra-compliance/internal/ngo"
)

// maxBodyBytes caps every request body; a donation CSV of several thousand
// rows is well inside it.
const maxBodyBytes = 8 << 20

// Server wires the local web interface and the JSON API over one Store. It is
// same-origin and loopback only, and makes no outbound request.
type Server struct {
	store *Store
	ui    fs.FS
	mux   *http.ServeMux
}

func NewServer(store *Store, ui fs.FS) *Server {
	s := &Server{store: store, ui: ui, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	// A page in another tab cannot post here as a "simple" form request: every
	// write must carry a JSON or CSV content type, which forces a preflight
	// that this server never answers.
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodDelete {
		ct := r.Header.Get("Content-Type")
		if !strings.HasPrefix(ct, "application/json") && !strings.HasPrefix(ct, "text/csv") {
			writeError(w, http.StatusUnsupportedMediaType, errors.New("send JSON or CSV"))
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.Handle("GET /", http.FileServerFS(s.ui))

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/entity", func(w http.ResponseWriter, r *http.Request) {
		// Marshalled under the read lock: the entity's maps must not be read
		// after the lock is released.
		s.read(w, r, func(_ *ngo.Register, e *ngo.Entity) any { raw, _ := json.Marshal(e); return json.RawMessage(raw) })
	})
	s.mux.HandleFunc("GET /api/calendar", s.handleCalendar)
	s.mux.HandleFunc("GET /api/10bd", s.handle10BD)
	s.mux.HandleFunc("GET /api/10bd.csv", s.handle10BDCSV)
	s.mux.HandleFunc("GET /api/10be", s.handle10BE)
	s.mux.HandleFunc("GET /api/fcra", s.handleFCRA)
	s.mux.HandleFunc("GET /api/checklists", func(w http.ResponseWriter, r *http.Request) {
		s.read(w, r, func(_ *ngo.Register, e *ngo.Entity) any { return e.ChecklistViews(r.URL.Query().Get("period")) })
	})

	s.mux.HandleFunc("PUT /api/entity", s.handlePutEntity)
	s.mux.HandleFunc("DELETE /api/entity", s.handleDeleteEntity)
	s.mux.HandleFunc("PUT /api/params", s.handlePutParams)
	s.mux.HandleFunc("PUT /api/donor", s.edit(func(e *ngo.Entity, r *http.Request, body []byte) (any, error) {
		var in ngo.Donor
		if err := decode(body, &in); err != nil {
			return nil, err
		}
		return e.PutDonor(in)
	}))
	s.mux.HandleFunc("PUT /api/donation", s.edit(func(e *ngo.Entity, r *http.Request, body []byte) (any, error) {
		var in ngo.Donation
		if err := decode(body, &in); err != nil {
			return nil, err
		}
		return e.PutDonation(in)
	}))
	s.mux.HandleFunc("POST /api/donations.csv", s.edit(func(e *ngo.Entity, r *http.Request, body []byte) (any, error) {
		return e.ImportDonations(bytes.NewReader(body))
	}))
	s.mux.HandleFunc("PUT /api/filing", s.edit(func(e *ngo.Entity, r *http.Request, body []byte) (any, error) {
		var in struct {
			Key     string   `json:"key"`
			FiledOn ngo.Date `json:"filedOn"`
			Ack     string   `json:"ack"`
		}
		if err := decode(body, &in); err != nil {
			return nil, err
		}
		return in, e.SetFiling(in.Key, ngo.Filing{FiledOn: in.FiledOn, Ack: in.Ack})
	}))
	s.mux.HandleFunc("PUT /api/tick", s.edit(func(e *ngo.Entity, r *http.Request, body []byte) (any, error) {
		var in struct {
			Key  string `json:"key"`
			Done bool   `json:"done"`
		}
		if err := decode(body, &in); err != nil {
			return nil, err
		}
		return in, e.SetTick(in.Key, in.Done)
	}))
	s.mux.HandleFunc("PUT /api/fcra", s.edit(func(e *ngo.Entity, r *http.Request, body []byte) (any, error) {
		var in struct {
			FY       string     `json:"fy"`
			Received ngo.Paise  `json:"received"`
			Admin    ngo.Paise  `json:"admin"`
			Utilised *ngo.Paise `json:"utilised"`
		}
		if err := decode(body, &in); err != nil {
			return nil, err
		}
		fy, err := ngo.ParseFY(in.FY)
		if err != nil {
			return nil, err
		}
		if in.Received < 0 || in.Admin < 0 || (in.Utilised != nil && *in.Utilised < 0) {
			return nil, errors.New("amounts cannot be negative")
		}
		e.FCRAYears[fy.String()] = ngo.FCRAYear{Received: in.Received, Admin: in.Admin, Utilised: in.Utilised}
		return in, nil
	}))
	s.mux.HandleFunc("DELETE /api/donor", s.edit(func(e *ngo.Entity, r *http.Request, _ []byte) (any, error) {
		return nil, e.DeleteDonor(r.URL.Query().Get("id"))
	}))
	s.mux.HandleFunc("DELETE /api/donation", s.edit(func(e *ngo.Entity, r *http.Request, _ []byte) (any, error) {
		return nil, e.DeleteDonation(r.URL.Query().Get("id"))
	}))
}

// ---------- reads ----------

type stateResponse struct {
	Today         ngo.Date        `json:"today"`
	DataFile      string          `json:"dataFile"`
	Params        ngo.Params      `json:"params"`
	Defaults      ngo.Params      `json:"defaults"`
	Entities      []entityBrief   `json:"entities"`
	IDCodes       []string        `json:"idCodes"`
	Sections      []string        `json:"sections"`
	DonationTypes []string        `json:"donationTypes"`
	Modes         []string        `json:"modes"`
	ImportColumns []string        `json:"importColumns"`
	Checklists    []ngo.Checklist `json:"checklists"`
}

type entityBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	out := stateResponse{
		Today: ngo.Today(), DataFile: s.store.Path(), Defaults: ngo.DefaultParams(), Entities: []entityBrief{},
		IDCodes: ngo.IDCodes, Sections: ngo.Sections, DonationTypes: ngo.DonationTypes, Modes: ngo.Modes,
		ImportColumns: ngo.ImportColumns, Checklists: ngo.Checklists,
	}
	s.store.Read(func(reg *ngo.Register) {
		out.Params = reg.Params
		for _, e := range reg.Entities {
			out.Entities = append(out.Entities, entityBrief{e.ID, e.Name})
		}
	})
	writeJSON(w, http.StatusOK, out)
}

type calendarResponse struct {
	AsOf   ngo.Date   `json:"asOf"`
	From   ngo.Date   `json:"from"`
	To     ngo.Date   `json:"to"`
	Items  []ngo.Due  `json:"items"`
	Counts ngo.Counts `json:"counts"`
}

func (s *Server) handleCalendar(w http.ResponseWriter, r *http.Request) {
	asOf, err := dateParam(r, "asOf", ngo.Today())
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	from, err := dateParam(r, "from", asOf.AddDays(-180))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	to, err := dateParam(r, "to", asOf.AddDays(365))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if to.Before(from) || ngo.DaysBetween(from, to) > 366*5 {
		writeError(w, http.StatusBadRequest, errors.New("the window must run forwards and be at most five years"))
		return
	}
	s.read(w, r, func(reg *ngo.Register, e *ngo.Entity) any {
		items := reg.Calendar(e, asOf, from, to)
		return calendarResponse{AsOf: asOf, From: from, To: to, Items: items, Counts: ngo.Summarise(items)}
	})
}

func (s *Server) handle10BD(w http.ResponseWriter, r *http.Request) {
	fy, asOf, err := fyAndAsOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.read(w, r, func(reg *ngo.Register, e *ngo.Entity) any { return reg.Form10BD(e, fy, asOf) })
}

func (s *Server) handle10BDCSV(w http.ResponseWriter, r *http.Request) {
	fy, asOf, err := fyAndAsOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var buf bytes.Buffer
	var name string
	var failure error
	status := http.StatusOK
	s.store.Read(func(reg *ngo.Register) {
		e, err := reg.Find(r.URL.Query().Get("entity"))
		if err != nil {
			status, failure = http.StatusNotFound, err
			return
		}
		name = e.PAN
		if name == "" {
			name = "entity"
		}
		if err := ngo.WriteForm10BDCSV(&buf, reg.Form10BD(e, fy, asOf)); err != nil {
			status, failure = http.StatusUnprocessableEntity, err
		}
	})
	if failure != nil {
		writeError(w, status, failure)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", strings.ToLower(strings.ReplaceAll(ngo.FormsFor(fy).Statement, " ", ""))+"-"+name+"-"+fy.String()+".csv"))
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) handle10BE(w http.ResponseWriter, r *http.Request) {
	fy, asOf, err := fyAndAsOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.read(w, r, func(reg *ngo.Register, e *ngo.Entity) any { return reg.Certificates(e, fy, asOf) })
}

func (s *Server) handleFCRA(w http.ResponseWriter, r *http.Request) {
	fy, _, err := fyAndAsOf(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.read(w, r, func(reg *ngo.Register, e *ngo.Entity) any { return reg.FCRA(e, fy) })
}

// ---------- writes ----------

func (s *Server) handlePutEntity(w http.ResponseWriter, r *http.Request) {
	var in ngo.Entity
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var out ngo.Entity
	if err := s.store.Write(func(reg *ngo.Register) (err error) {
		out, err = reg.PutEntity(in)
		return err
	}); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDeleteEntity(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if err := s.store.Write(func(reg *ngo.Register) error { return reg.DeleteEntity(id) }); err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

func (s *Server) handlePutParams(w http.ResponseWriter, r *http.Request) {
	var in ngo.Params
	if err := decodeBody(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := in.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	if err := s.store.Write(func(reg *ngo.Register) error { reg.Params = in; return nil }); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

// edit runs fn on the entity named by ?entity= under the write lock and saves.
// A failed edit saves nothing.
func (s *Server) edit(fn func(e *ngo.Entity, r *http.Request, body []byte) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
		if err != nil || len(body) > maxBodyBytes {
			writeError(w, http.StatusRequestEntityTooLarge, errors.New("the request is too large"))
			return
		}
		var out any
		err = s.store.Write(func(reg *ngo.Register) error {
			e, err := reg.Find(r.URL.Query().Get("entity"))
			if err != nil {
				return err
			}
			out, err = fn(e, r, body)
			return err
		})
		if err != nil {
			writeError(w, statusFor(err), err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// read runs fn against the entity named by ?entity= under the read lock.
func (s *Server) read(w http.ResponseWriter, r *http.Request, fn func(reg *ngo.Register, e *ngo.Entity) any) {
	var out any
	var failure error
	s.store.Read(func(reg *ngo.Register) {
		e, err := reg.Find(r.URL.Query().Get("entity"))
		if err != nil {
			failure = err
			return
		}
		out = fn(reg, e)
	})
	if failure != nil {
		writeError(w, statusFor(failure), failure)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ---------- plumbing ----------

func fyAndAsOf(r *http.Request) (ngo.FY, ngo.Date, error) {
	asOf, err := dateParam(r, "asOf", ngo.Today())
	if err != nil {
		return 0, ngo.Date{}, err
	}
	raw := r.URL.Query().Get("fy")
	if raw == "" {
		return ngo.FYOf(asOf) - 1, asOf, nil
	}
	fy, err := ngo.ParseFY(raw)
	return fy, asOf, err
}

func dateParam(r *http.Request, name string, fallback ngo.Date) (ngo.Date, error) {
	parsed, err := ngo.ParseDate(r.URL.Query().Get(name))
	if err != nil {
		return ngo.Date{}, fmt.Errorf("%s: %w", name, err)
	}
	if parsed.IsZero() {
		return fallback, nil
	}
	return parsed, nil
}

func statusFor(err error) int {
	if errors.Is(err, ngo.ErrNotFound) {
		return http.StatusNotFound
	}
	return http.StatusUnprocessableEntity
}

func decode(body []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return nil
}

func decodeBody(r *http.Request, target any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes))
	if err != nil {
		return fmt.Errorf("could not read the request: %w", err)
	}
	return decode(body, target)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(true)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
