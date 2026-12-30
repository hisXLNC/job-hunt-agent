package store

import "testing"

// A role set aside before it was ever read is counted under "Set aside", so
// the list of set-aside roles has it too. An open role still unread stays out.
func TestASetAsideRoleNeverReadIsStillListed(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.db.Exec(`INSERT INTO companies(name, norm, state, source, plan, created_at) VALUES('Maple Ledger','maple ledger','following','search','{}',0)`)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := res.LastInsertId()
	for key, v := range map[string][2]string{"a": {"new", "screened"}, "b": {"new", ""}, "c": {"found", ""}, "d": {"found", "screened"}} {
		if _, err := s.db.Exec(`INSERT INTO roles(company_id, key, title, url, stage, closed, first_seen_at, last_seen_at, stage_at) VALUES(?,?,?,?,?,?,0,0,0)`, c, key, "Tax Manager "+key, "https://x/"+key, v[0], v[1]); err != nil {
			t.Fatal(err)
		}
	}
	for name, f := range map[string]struct {
		f    RoleFilter
		want int
	}{"set aside": {RoleFilter{Closed: []string{"screened"}}, 2}, "open": {RoleFilter{}, 1}, "every one": {RoleFilter{Closed: []string{"*"}}, 3}, "unread too": {RoleFilter{Closed: []string{"*"}, Unread: true}, 4}} {
		if _, n, err := s.Roles(f.f); err != nil || n != f.want {
			t.Errorf("%s: %d roles (%v), want %d", name, n, err, f.want)
		}
	}
	if n, _ := s.RoleCounts(); n["closed:screened"] != 2 {
		t.Errorf("counted %d set aside, want 2", n["closed:screened"])
	}
}
