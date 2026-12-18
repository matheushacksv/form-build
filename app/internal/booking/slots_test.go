package booking

import (
	"testing"
	"time"
)

func at(day, hhmm string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" "+hhmm, Location)
	if err != nil {
		panic(err)
	}
	return t
}

func clocks(list []time.Time) []string {
	out := []string{}
	for _, t := range list {
		out = append(out, t.In(Location).Format("15:04"))
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestBusinessDaysFridayShowsFridayMondayTuesday(t *testing.T) {
	got := BusinessDays(at("2026-10-09", "15:00"), 3)
	want := []string{"2026-10-09", "2026-10-12", "2026-10-13"}
	for i, d := range got {
		if d.Format("2006-01-02") != want[i] {
			t.Fatalf("day %d = %s, want %s", i, d.Format("2006-01-02"), want[i])
		}
	}
}

func TestBusinessDaysSaturdayStartsMonday(t *testing.T) {
	got := BusinessDays(at("2026-10-10", "09:00"), 3)
	want := []string{"2026-10-12", "2026-10-13", "2026-10-14"}
	for i, d := range got {
		if d.Format("2006-01-02") != want[i] {
			t.Fatalf("day %d = %s, want %s", i, d.Format("2006-01-02"), want[i])
		}
	}
}

func TestFreeSlotsGridMinusBusy(t *testing.T) {
	monday := at("2026-10-05", "00:00")
	busy := []Interval{{at("2026-10-05", "09:15"), at("2026-10-05", "09:45")}}
	got := FreeSlots(Hours{"1": {{"09:00", "10:00"}}}, busy, []time.Time{monday, monday.AddDate(0, 0, 1)}, 15*time.Minute, at("2026-10-05", "00:00"))
	// Tuesday has no key in the hours: no slots.
	if want := []string{"09:00", "09:45"}; !equal(clocks(got), want) {
		t.Fatalf("got %v, want %v", clocks(got), want)
	}
}

func TestFreeSlotsRespectsNotice(t *testing.T) {
	got := FreeSlots(Hours{"1": {{"09:00", "10:00"}}}, nil, []time.Time{at("2026-10-05", "00:00")}, 15*time.Minute, at("2026-10-05", "09:30"))
	if want := []string{"09:30", "09:45"}; !equal(clocks(got), want) {
		t.Fatalf("got %v, want %v", clocks(got), want)
	}
}

func TestFreeSlotsSundayIsZero(t *testing.T) {
	sunday := at("2026-10-04", "00:00")
	got := FreeSlots(Hours{"0": {{"10:00", "11:00"}}}, nil, []time.Time{sunday}, 30*time.Minute, sunday)
	if want := []string{"10:00", "10:30"}; !equal(clocks(got), want) {
		t.Fatalf("got %v, want %v", clocks(got), want)
	}
}

func TestFreeSlotsLastSlotMustFit(t *testing.T) {
	got := FreeSlots(Hours{"1": {{"09:00", "10:00"}}}, nil, []time.Time{at("2026-10-05", "00:00")}, 45*time.Minute, at("2026-10-05", "00:00"))
	if want := []string{"09:00"}; !equal(clocks(got), want) {
		t.Fatalf("got %v, want %v", clocks(got), want)
	}
}

func TestFreeSlotsIgnoresBadTimes(t *testing.T) {
	got := FreeSlots(Hours{"1": {{"9h", "10:00"}}}, nil, []time.Time{at("2026-10-05", "00:00")}, 30*time.Minute, at("2026-10-05", "00:00"))
	if len(got) != 0 {
		t.Fatalf("got %v", clocks(got))
	}
}
