package analytics

import (
	"testing"
	"time"
)

func TestExact(t *testing.T) {
	for _, s := range []string{"0.0000001", "100000000000000", "1e2", "NaN", ""} {
		if _, e := Money(s); e == nil {
			t.Fatal(s)
		}
	}
	d, e := Money("-99999999999999.999999")
	if e != nil || d.String() != "-99999999999999.999999" {
		t.Fatal(d, e)
	}
}
func TestWindow(t *testing.T) {
	loc, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	now := time.Date(2026, 3, 9, 15, 0, 0, 0, loc)
	for week, hours := range map[bool]int{false: 23, true: 167} {
		a, b := Previous(now, loc, week)
		if b.Sub(a) != time.Duration(hours)*time.Hour || b.In(loc).Hour() != 0 || a.Location() != time.UTC {
			t.Fatal(a, b)
		}
	}
}
