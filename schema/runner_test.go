package schema

import "testing"

func TestInterrupted(t *testing.T) {
	plan := []Migration{{1, "CREATE TABLE x"}}
	h := []Entry{{1, plan[0].sum(), "applying"}}
	if _, e := check(plan, h); e != ErrBlocked {
		t.Fatal(e)
	}
	h = append(h, Entry{1, plan[0].sum(), "applied"})
	if n, e := check(plan, h); n != 1 || e != nil {
		t.Fatal(n, e)
	}
	if _, e := check(nil, h); e != ErrDrift {
		t.Fatal(e)
	}
}
