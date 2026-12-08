// Package ngo holds the compliance rules for an Indian NGO, charitable trust,
// society or Section 8 company: the statutory calendar, the donor register,
// the Form 10BD statement and Form 10BE certificates, the FCRA checks and the
// readiness checklists. It is pure: no I/O, no clock except Today, no network.
package ngo

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Date is a civil date with no time of day and no zone. The zero Date means
// "not recorded" and marshals to "".
type Date struct{ t time.Time }

// On builds a date; out-of-range days roll over the way time.Date does.
func On(y int, m time.Month, d int) Date { return Date{time.Date(y, m, d, 0, 0, 0, 0, time.UTC)} }

// Today is the local calendar date, which is what a due date is compared to.
func Today() Date {
	now := time.Now()
	return On(now.Year(), now.Month(), now.Day())
}

// ParseDate reads YYYY-MM-DD. An empty string is the zero Date.
func ParseDate(s string) (Date, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Date{}, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return Date{}, fmt.Errorf("%q is not a date in the form YYYY-MM-DD", s)
	}
	return Date{t}, nil
}

func (d Date) IsZero() bool { return d.t.IsZero() }

func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return d.t.Format("2006-01-02")
}

func (d Date) Year() int          { return d.t.Year() }
func (d Date) Month() time.Month  { return d.t.Month() }
func (d Date) Day() int           { return d.t.Day() }
func (d Date) Before(o Date) bool { return d.t.Before(o.t) }
func (d Date) After(o Date) bool  { return d.t.After(o.t) }
func (d Date) AddDays(n int) Date { return Date{d.t.AddDate(0, 0, n)} }

// AddMonths moves by whole months and clamps to the end of a shorter month, so
// 31 August less six months is 28 or 29 February, never 2 or 3 March.
func (d Date) AddMonths(n int) Date {
	if d.IsZero() {
		return d
	}
	first := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, n, 0)
	day := min(d.Day(), daysIn(first.Year(), first.Month()))
	return On(first.Year(), first.Month(), day)
}

// DaysBetween is b minus a in calendar days.
func DaysBetween(a, b Date) int { return int(b.t.Sub(a.t).Hours() / 24) }

// Earlier returns the earlier of two dates, ignoring a zero one.
func Earlier(a, b Date) Date {
	if a.IsZero() || (!b.IsZero() && b.Before(a)) {
		return b
	}
	return a
}

func daysIn(y int, m time.Month) int { return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day() }

func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

func (d *Date) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return fmt.Errorf("a date must be a string: %w", err)
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// FY is an Indian financial year, named by the calendar year it starts in:
// FY(2025) runs 1 April 2025 to 31 March 2026 and prints as "2025-26".
type FY int

func FYOf(d Date) FY {
	if d.Month() >= time.April {
		return FY(d.Year())
	}
	return FY(d.Year() - 1)
}

func (f FY) Start() Date { return On(int(f), time.April, 1) }
func (f FY) End() Date   { return On(int(f)+1, time.March, 31) }
func (f FY) String() string {
	return fmt.Sprintf("%d-%02d", int(f), (int(f)+1)%100)
}

// Contains reports whether d falls inside the year.
func (f FY) Contains(d Date) bool { return FYOf(d) == f }

// ParseFY reads "2025-26" (or just "2025").
func ParseFY(s string) (FY, error) {
	s = strings.TrimSpace(s)
	head, tail, hasTail := strings.Cut(s, "-")
	y, err := strconv.Atoi(head)
	if err != nil || y < 1990 || y > 2200 {
		return 0, fmt.Errorf("%q is not a financial year like 2025-26", s)
	}
	f := FY(y)
	if hasTail && tail != fmt.Sprintf("%02d", (y+1)%100) {
		return 0, fmt.Errorf("%q is not a financial year like 2025-26", s)
	}
	return f, nil
}

// MonthDay is an annual due date such as 31 May. The year is worked out from
// the financial year it belongs to.
type MonthDay struct {
	Month int `json:"month"`
	Day   int `json:"day"`
}

func (md MonthDay) Validate() error {
	if md.Month < 1 || md.Month > 12 {
		return fmt.Errorf("month %d is not 1 to 12", md.Month)
	}
	// 29 February is refused: it would not exist in three years out of four.
	if md.Day < 1 || md.Day > daysIn(2025, time.Month(md.Month)) {
		return fmt.Errorf("day %d does not exist in month %d every year", md.Day, md.Month)
	}
	return nil
}

// After is the first occurrence of the month and day strictly after the end
// of the financial year — so 31 May for FY 2025-26 is 31 May 2026, and a due
// date set to 31 January means 31 January 2027.
func (md MonthDay) After(f FY) Date {
	end := f.End()
	d := On(end.Year(), time.Month(md.Month), md.Day)
	if !d.After(end) {
		d = On(end.Year()+1, time.Month(md.Month), md.Day)
	}
	return d
}
