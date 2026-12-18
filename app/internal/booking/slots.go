package booking

import (
	"slices"
	"time"
	_ "time/tzdata" // the slim image has no zoneinfo
)

// Location is the time zone of seller hours and of "business days".
var Location = mustLoad("America/Sao_Paulo")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Interval is a busy period.
type Interval struct{ Start, End time.Time }

// Hours is a seller's working hours: weekday ("0" = Sunday) to [start, end] pairs "HH:MM".
type Hours = map[string][][2]string

// BusinessDays returns the next n days from Monday to Friday, counting today when it is
// one. Today is kept even with no time left in it: on a Friday afternoon the calendar
// shows Friday (empty), Monday and Tuesday, not Wednesday. Holidays count as business days.
func BusinessDays(today time.Time, n int) []time.Time {
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, Location)
	var out []time.Time
	for len(out) < n {
		if wd := day.Weekday(); wd != time.Saturday && wd != time.Sunday {
			out = append(out, day)
		}
		day = day.AddDate(0, 0, 1)
	}
	return out
}

// FreeSlots is the working-hours grid, stepping by length, minus busy time. A slot starts
// at notBefore or later and may not overlap any busy interval.
func FreeSlots(hours Hours, busy []Interval, days []time.Time, length time.Duration, notBefore time.Time) []time.Time {
	var out []time.Time
	for _, day := range days {
		for _, span := range hours[string('0'+rune(day.Weekday()))] {
			from, ok1 := clock(day, span[0])
			to, ok2 := clock(day, span[1])
			if !ok1 || !ok2 {
				continue
			}
			for t := from; !t.Add(length).After(to); t = t.Add(length) {
				if t.Before(notBefore) {
					continue
				}
				end := t.Add(length)
				if !slices.ContainsFunc(busy, func(b Interval) bool { return t.Before(b.End) && end.After(b.Start) }) {
					out = append(out, t)
				}
			}
		}
	}
	return out
}

// clock is the instant of "HH:MM" on a day in Location.
func clock(day time.Time, hhmm string) (time.Time, bool) {
	m, ok := parseClock(hhmm)
	if !ok {
		return time.Time{}, false
	}
	return time.Date(day.Year(), day.Month(), day.Day(), m/60, m%60, 0, 0, Location), true
}

// parseClock reads "HH:MM" (00:00 to 23:59) as minutes since midnight.
func parseClock(s string) (int, bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	d := func(i int) int { return int(s[i] - '0') }
	for _, i := range []int{0, 1, 3, 4} {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	h, m := d(0)*10+d(1), d(3)*10+d(4)
	if h > 23 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}
