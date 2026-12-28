package ngo

import (
	"fmt"
	"strings"
)

// Paise is an amount of Indian money in paise. Every sum in this package is
// integer arithmetic on Paise; no amount ever passes through a float.
type Paise int64

// maxRupeeDigits keeps a parsed amount far inside int64 even after it is
// multiplied by a day count or a percentage.
const maxRupeeDigits = 13

// ParseRupees reads an amount typed by a person: "1,23,456.50", "₹ 500",
// "2000". Up to two decimal places; negative amounts are refused.
func ParseRupees(s string) (Paise, error) {
	clean := strings.NewReplacer(",", "", " ", "", "₹", "", "Rs.", "", "Rs", "", "INR", "").Replace(strings.TrimSpace(s))
	if clean == "" {
		return 0, fmt.Errorf("an amount is required")
	}
	whole, frac, hasFrac := strings.Cut(clean, ".")
	if whole == "" {
		whole = "0"
	}
	if !digitsOnly(whole) || len(whole) > maxRupeeDigits || (hasFrac && (len(frac) == 0 || len(frac) > 2 || !digitsOnly(frac))) {
		return 0, fmt.Errorf("%q is not an amount in rupees (up to two decimal places)", s)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	var p int64
	for _, c := range whole + frac {
		p = p*10 + int64(c-'0')
	}
	return Paise(p), nil
}

func digitsOnly(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

// Rupees prints plain rupees for a file: "1234.50", or "1234" when there are
// no paise.
func (p Paise) Rupees() string {
	sign := ""
	if p < 0 {
		sign, p = "-", -p
	}
	if p%100 == 0 {
		return fmt.Sprintf("%s%d", sign, p/100)
	}
	return fmt.Sprintf("%s%d.%02d", sign, p/100, p%100)
}

// Percent is n per cent of p, rounded down to the paisa.
func (p Paise) Percent(n int) Paise { return p * Paise(n) / 100 }

// Grouped is Rupees with Indian digit grouping, for prose: 1000000 rupees
// prints as 10,00,000.
func (p Paise) Grouped() string {
	whole, frac, hasFrac := strings.Cut(p.Rupees(), ".")
	sign := ""
	if strings.HasPrefix(whole, "-") {
		sign, whole = "-", whole[1:]
	}
	if len(whole) > 3 {
		head, tail := whole[:len(whole)-3], whole[len(whole)-3:]
		var parts []string
		for len(head) > 2 {
			parts = append([]string{head[len(head)-2:]}, parts...)
			head = head[:len(head)-2]
		}
		whole = strings.Join(append(append([]string{head}, parts...), tail), ",")
	}
	if hasFrac {
		return sign + whole + "." + frac
	}
	return sign + whole
}
