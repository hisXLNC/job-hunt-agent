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
		{"Tax Manager (Contract)", "", "Tax Manager (Permanent)", "", false},
		{"Tax Manager (Contract)", "", "Tax Manager", "", false},
		{"Tax Manager, Part-time", "", "Tax Manager", "", false},
		{"C++ Developer", "", "C# Developer", "", false},
		{"Manager, Back Office", "", "Manager, Back", "", false},
		{"Account Mgr - New York (On-site)", "New York, NY", "Account Manager", "New York", true},
		{"Acct Manager", "", "Accountant Manager", "", false},
		{"税务经理", "", "税务经理", "", true},
		{"税务经理 (Remote)", "", "税务经理", "", true},
		{"税务经理", "", "财务经理", "", false},
		{"Analyste fiscalité", "", "ANALYSTE FISCALITÉ", "", true},
	} {
		if got := SameTitle(c.a, c.ap, c.b, c.bp); got != c.want {
			t.Errorf("SameTitle(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
