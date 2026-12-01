package engine

import (
	"testing"

	"jobhunt/internal/store"
)

func TestLimitsApplyToRolesAlreadyFound(t *testing.T) {
	e, _ := newEngine(t)
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Acme", State: "following"})
	add := func(key, title string) int64 {
		id, err := e.S.AddRole(store.Role{CompanyID: c.ID, Key: key, Title: title, Description: goodAd, Applicants: -1})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	contract := add("a:1", "Tax Manager (12-month contract)")
	saved := add("a:2", "Tax Lead - Contract")
	e.S.SetSaved(saved, true)
	said := add("a:3", "Tax Analyst, fixed-term")
	e.S.CloseRole(said, "no", "Not this kind of contract")
	perm := add("a:4", "Tax Technology Manager")

	p := e.S.Profile()
	p.NoTypes = []string{"contract"}
	e.S.SaveProfile(p)
	aside, back, err := e.ApplyLimits()
	if err != nil || aside != 1 || back != 0 {
		t.Fatalf("aside %d back %d %v", aside, back, err)
	}
	if r, _ := e.S.Role(contract); r.Closed != "screened" || r.ClosedWhy != "A kind of job you ruled out (contract)" {
		t.Fatalf("contract = %q %q", r.Closed, r.ClosedWhy)
	}
	if r, _ := e.S.Role(saved); r.Closed != "" {
		t.Fatal("a role the person saved was set aside")
	}
	if r, _ := e.S.Role(perm); r.Closed != "" {
		t.Fatal("a permanent role was set aside")
	}

	// Turned off again: the contract comes back, the one said no to does not.
	p.NoTypes = nil
	e.S.SaveProfile(p)
	if _, back, _ := e.ApplyLimits(); back != 1 {
		t.Fatalf("back = %d", back)
	}
	if r, _ := e.S.Role(contract); r.Closed != "" {
		t.Fatal("the contract did not come back")
	}
	if r, _ := e.S.Role(said); r.Closed != "no" {
		t.Fatal("a role said no to was reopened")
	}
}

func TestLimitsSetAsideARolePreparedOnItsOwn(t *testing.T) {
	e, _ := newEngine(t)
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Acme", State: "following"})
	id, _ := e.S.AddRole(store.Role{CompanyID: c.ID, Key: "a:1", Title: "Tax Manager - Contract", Description: goodAd, Applicants: -1})
	e.S.Advance(id, "ready")
	e.S.SaveDoc(id, "letter", LetterDoc{Text: "Dear Acme"})
	p := e.S.Profile()
	p.NoTypes = []string{"contract"}
	e.S.SaveProfile(p)
	if aside, _, _ := e.ApplyLimits(); aside != 1 {
		t.Fatalf("aside = %d", aside)
	}
	if ok, _ := e.S.Doc(id, "letter", &LetterDoc{}); !ok {
		t.Fatal("the letter was lost")
	}
}

// Muting an employer sets aside its open roles the person has not acted on;
// taking the mute off brings back those and no others.
func TestMutingAnEmployerSetsItsOpenRolesAside(t *testing.T) {
	e, _ := newEngine(t)
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Quiet Corp", State: "following"})
	add := func(key string) int64 {
		id, err := e.S.AddRole(store.Role{CompanyID: c.ID, Key: key, Source: "greenhouse", Title: "Tax Manager " + key, Applicants: -1})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	unread, found, applied, no, other := add("q:1"), add("q:2"), add("q:3"), add("q:4"), add("q:5")
	e.S.Advance(found, "found")
	e.S.Advance(applied, "applied")
	e.S.CloseRole(no, "no", "not for me")
	e.S.CloseRole(other, "screened", "Title isn't in your field")
	if err := e.MuteEmployer(c.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{unread, found} {
		if r, _ := e.S.Role(id); r.Closed != "screened" || r.ClosedWhy != store.MutedWhy {
			t.Errorf("role %d still shown: %q %q", id, r.Closed, r.ClosedWhy)
		}
	}
	if r, _ := e.S.Role(applied); r.Closed != "" {
		t.Error("an application was closed")
	}
	if err := e.SetEmployerState(c.ID, "following"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{unread, found} {
		if r, _ := e.S.Role(id); r.Closed != "" {
			t.Errorf("role %d not back", id)
		}
	}
	if r, _ := e.S.Role(no); r.Closed != "no" {
		t.Error("a role said no to came back")
	}
	if r, _ := e.S.Role(other); r.Closed != "screened" {
		t.Error("a role set aside for another reason came back")
	}
}

// However an employer came to be muted, its untouched roles are set aside at
// the next tidy; a bookmarked one stays; and roles set aside for a mute that
// is no longer there come back.
func TestRolesFollowAMuteMadeAnotherWay(t *testing.T) {
	e, _ := newEngine(t)
	c, _, _ := e.S.UpsertCompany(store.Company{Name: "Merged Corp", State: "following"})
	plain, _ := e.S.AddRole(store.Role{CompanyID: c.ID, Key: "m:1", Source: "greenhouse", Title: "Analyst", Applicants: -1})
	marked, _ := e.S.AddRole(store.Role{CompanyID: c.ID, Key: "m:2", Source: "greenhouse", Title: "Manager", Applicants: -1})
	e.S.SetSaved(marked, true)
	c.State = "muted" // as a merge or the bring-over would
	e.S.SaveCompany(c)
	e.keepMutedAside()
	if r, _ := e.S.Role(plain); r.ClosedWhy != store.MutedWhy {
		t.Errorf("still shown: %q %q", r.Closed, r.ClosedWhy)
	}
	if r, _ := e.S.Role(marked); r.Closed != "" {
		t.Error("a bookmarked role was set aside")
	}
	// A limit lifted meanwhile does not bring it back.
	if ok, _ := e.S.Unscreen(plain); ok {
		t.Error("brought back while the employer is muted")
	}
	c.State = "following"
	e.S.SaveCompany(c)
	e.keepMutedAside()
	if r, _ := e.S.Role(plain); r.Closed != "" {
		t.Error("not back after the mute went")
	}
}
