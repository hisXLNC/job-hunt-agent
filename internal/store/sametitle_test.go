package store

import "testing"

func TestSameTitle(t *testing.T) {
	for _, c := range []struct {
		a, ap, b, bp string
		want         bool
	}{
		{"Senior Tax Analyst", "Toronto, ON", "Sr. Tax Analyst", "Toronto, Ontario, Canada", true},
		{"Tax Analyst (Hybrid)", "Toronto, ON", "Tax Analyst", "Toronto", true},
		{"Tax Analyst - Toronto", "Toronto, ON", "Tax Analyst", "Toronto, ON", true},
		{"Tax Mgr, Full-Time", "", "Tax Manager", "", true},
		{"Senior Tax Analyst", "", "Tax Analyst", "", false},
		{"Tax Manager, Indirect", "", "Tax Manager, Direct", "", false},
		{"Tax Analyst", "", "Tax Analyst II", "", false},
		{"Remote", "", "Hybrid", "", false},
	} {
		if got := SameTitle(c.a, c.ap, c.b, c.bp); got != c.want {
			t.Errorf("SameTitle(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
