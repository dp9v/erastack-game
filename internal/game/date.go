// Package game holds the rules: date comparison, placement and turns.
// It knows nothing about networking or storage.
package game

import (
	"cmp"
	"errors"
)

// Date is a calendar date of varying precision. BC years are negative and
// there is no year 0. Month and Day are 0 when unknown.
type Date struct {
	Year  int64 `json:"year"`
	Month int   `json:"month,omitempty"`
	Day   int   `json:"day,omitempty"`
}

const (
	MinYear = -20_000_000_000 // older than the universe
	MaxYear = 9999
)

var ErrInvalidDate = errors.New("invalid date")

func (d Date) Validate() error {
	if d.Year == 0 || d.Year < MinYear || d.Year > MaxYear {
		return ErrInvalidDate
	}
	if d.Month < 0 || d.Month > 12 || d.Day < 0 || (d.Day > 0 && d.Month == 0) {
		return ErrInvalidDate
	}
	if d.Day > daysIn(d.Year, d.Month) {
		return ErrInvalidDate
	}
	return nil
}

func daysIn(year int64, month int) int {
	switch month {
	case 2:
		// Before the Gregorian calendar the leap year convention varies
		// between sources, so 29 February is always accepted there.
		if year < 1583 || (year%4 == 0 && (year%100 != 0 || year%400 == 0)) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

// Compare orders two dates at the precision they share. It returns 0 when that
// precision cannot tell them apart, for example 1969 and 20 July 1969.
func Compare(a, b Date) int {
	if a.Year != b.Year {
		return cmp.Compare(a.Year, b.Year)
	}
	if a.Month == 0 || b.Month == 0 {
		return 0
	}
	if a.Month != b.Month {
		return cmp.Compare(a.Month, b.Month)
	}
	if a.Day == 0 || b.Day == 0 {
		return 0
	}
	return cmp.Compare(a.Day, b.Day)
}

// SlotRange returns the first and last slots where d fits. Slot i is the gap
// before timeline[i]. Every card is checked, because with mixed precision the
// two neighbours alone are not enough. In a valid timeline there is always at
// least one slot.
func SlotRange(timeline []Card, d Date) (first, last int) {
	last = len(timeline)
	for i, c := range timeline {
		switch Compare(c.Date, d) {
		case -1:
			first = i + 1
		case 1:
			last = min(last, i)
		}
	}
	return first, last
}
