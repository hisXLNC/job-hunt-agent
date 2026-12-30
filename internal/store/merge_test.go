package store

import "testing"

// "BMO" and "Bank of Montreal" are one employer: new postings land on one,
// and the two saved before are put together with all their roles.
func TestSameEmployerUnderTwoNames(t *testing.T) {
	for in, want := range map[string]string{"Bank of Montreal": "bmo", "BMO Financial Group": "bmo", "BMO": "bmo",
		"Royal Bank of Canada": "rbc", "TD Bank Group": "td", "The Toronto-Dominion Bank": "td", "Scotiabank": "scotiabank",
		"Canadian Imperial Bank of Commerce": "cibc", "National Bank of Canada": "national bank", "Thomson Reuters Canada Ltd.": "thomson reuters"} {
		if got := NormName(in); got != want {
			t.Errorf("NormName(%q) = %q, want %q", in, got, want)
		}
	}
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	// As earlier versions saved them.
	add := func(name, norm, state string) int64 {
		res, err := s.db.Exec(`INSERT INTO companies(name, norm, state, source, plan, created_at) VALUES(?,?,?,?,'{}',0)`, name, norm, state, "search")
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	bmo, bank, other := add("BMO", "bmo", "suggested"), add("Bank of Montreal", "bank of montreal", "following"), add("Dentalcorp", "dentalcorp", "suggested")
	role := func(c int64, key string) {
		if _, err := s.db.Exec(`INSERT INTO roles(company_id, key, title, url, first_seen_at, last_seen_at, stage_at) VALUES(?,?,?,?,0,0,0)`, c, key, "Digital Product Manager", "https://x/"+key); err != nil {
			t.Fatal(err)
		}
	}
	role(bmo, "a")
	role(bank, "b")
	role(bank, "c")
	role(other, "d")
	if n := s.MergeSameEmployers(); n != 1 {
		t.Fatalf("merged %d", n)
	}
	c, err := s.CompanyByName("BMO Financial Group")
	if err != nil || c.ID != bank || c.Name != "Bank of Montreal" || c.State != "following" {
		t.Fatalf("kept %+v, %v", c, err)
	}
	if n := s.Count(`SELECT COUNT(*) FROM roles WHERE company_id = ?`, bank); n != 3 {
		t.Errorf("roles moved: %d of 3", n)
	}
	if _, err := s.Company(bmo); err == nil {
		t.Error("the other one is still there")
	}
	if got, isNew, _ := s.UpsertCompany(Company{Name: "BMO"}); isNew || got.ID != bank {
		t.Errorf("a new posting from BMO went to %+v", got)
	}
	if s.MergeSameEmployers() != 0 {
		t.Error("merged again")
	}
}

// An employer the person muted stays muted when it is put together with the
// same employer under another name, whichever of the two has more roles.
func TestMergeKeepsAMutedEmployerMuted(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	add := func(name, norm, state string) int64 {
		res, err := s.db.Exec(`INSERT INTO companies(name, norm, state, source, plan, created_at) VALUES(?,?,?,?,'{}',0)`, name, norm, state, "search")
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	muted, other := add("BMO", "bmo", "muted"), add("Bank of Montreal", "bank of montreal", "following")
	for _, key := range []string{"a", "b"} {
		if _, err := s.db.Exec(`INSERT INTO roles(company_id, key, title, url, first_seen_at, last_seen_at, stage_at) VALUES(?,?,?,?,0,0,0)`, other, key, "Analyst", "https://x/"+key); err != nil {
			t.Fatal(err)
		}
	}
	if n := s.MergeSameEmployers(); n != 1 {
		t.Fatalf("merged %d", n)
	}
	if _, err := s.Company(muted); err == nil {
		t.Error("the one with fewer roles is still there")
	}
	if c, err := s.CompanyByName("BMO"); err != nil || c.State != "muted" {
		t.Fatalf("a muted employer came back: %+v, %v", c, err)
	}
	// The other way round: the muted one has the roles and is the one kept.
	kept, _ := add("RBC", "rbc", "muted"), add("Royal Bank of Canada", "royal bank of canada", "following")
	if _, err := s.db.Exec(`INSERT INTO roles(company_id, key, title, url, first_seen_at, last_seen_at, stage_at) VALUES(?,?,?,?,0,0,0)`, kept, "c", "Analyst", "https://x/c"); err != nil {
		t.Fatal(err)
	}
	if n := s.MergeSameEmployers(); n != 1 {
		t.Fatalf("merged %d", n)
	}
	if c, err := s.CompanyByName("Royal Bank of Canada"); err != nil || c.ID != kept || c.State != "muted" {
		t.Fatalf("a muted employer came back: %+v, %v", c, err)
	}
}

func TestSamePlace(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Toronto, ON", "Toronto ON", true}, {"Toronto, ON", "Remote, Canada", true}, {"Remote", "Ottawa (ON)", true},
		{"", "Calgary", true}, {"Toronto, ON", "Calgary, AB", false},
	} {
		if got := samePlace(c.a, c.b); got != c.want {
			t.Errorf("samePlace(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestNamesInAnyAlphabetAreTheirOwn(t *testing.T) {
	for a, b := range map[string]string{"Société Générale S.A.": "Societe Generale", "L'Oréal": "Loreal", "Nestlé UK Ltd": "Nestle", "Deloitte Ireland": "Deloitte", "PwC Canada": "PwC", "Philips N.V.": "Philips", "National Bank K.S.C.P.": "National Bank", "Bosch GmbH & Co. KG": "Bosch", "Atlassian Pty Ltd": "Atlassian", "Eni S.p.A": "Eni SPA", "J.P. Morgan": "J P Morgan", "KPMG New Zealand": "KPMG", "Ørsted": "Orsted", "Müller GmbH": "Muller", "بنك الكويت": "بنك الكويت"} {
		if NormName(a) != NormName(b) || NormName(a) == "" {
			t.Errorf("%q is %q, %q is %q", a, NormName(a), b, NormName(b))
		}
	}
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	seen := map[int64]string{}
	for _, n := range []string{"بنك الكويت الوطني", "بيت التمويل", "楽天", "トヨタ", "Газпром", "Air France", "Air India", "Bank of Ireland", "Bank of England"} {
		c, _, err := s.UpsertCompany(Company{Name: n})
		if err != nil {
			t.Fatal(err)
		}
		if other := seen[c.ID]; other != "" {
			t.Errorf("%q was taken for %q", n, other)
		}
		seen[c.ID] = n
	}
}
