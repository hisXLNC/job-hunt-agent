package store

import "testing"

// A person whose letters were in the old usual style is moved to the short
// one once; choosing Standard again afterwards sticks. Someone who chose
// another style keeps it, and a store with no profile yet gets none written.
func TestLettersMoveToTheShortStyleOnce(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	s.LettersToThePoint()
	var p Profile
	if ok, _ := s.Get("profile", &p); ok {
		t.Fatal("a profile was written where there was none")
	}
	if got := s.Profile().LetterStyle; got != "brief" {
		t.Fatalf("with nothing chosen: %q", got)
	}

	for was, want := range map[string]string{"standard": "brief", "": "brief", "warm": "warm"} {
		s, _ := Open(":memory:")
		s.SaveProfile(Profile{Name: "Sam Rivera", LetterStyle: was})
		s.LettersToThePoint()
		if got := s.Profile().LetterStyle; got != want {
			t.Errorf("from %q: %q, want %q", was, got, want)
		}
		p := s.Profile()
		p.LetterStyle = "standard"
		s.SaveProfile(p)
		s.LettersToThePoint()
		if got := s.Profile().LetterStyle; got != "standard" {
			t.Errorf("from %q: the person's own choice did not stick: %q", was, got)
		}
	}
}

func TestACVSetAsideIsKeptAndNotInUse(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	first, _ := s.AddCV(CV{Name: "CV", Text: "as it was"}, nil)
	second, _ := s.AddCV(CV{Name: "CV", Text: "said again"}, nil)
	if err := s.SetCVAside(first, second); err != nil {
		t.Fatal(err)
	}
	inUse, _ := s.CVs()
	aside, _ := s.CVsAside()
	if len(inUse) != 1 || inUse[0].ID != second || len(aside) != 1 || aside[0].ID != first || aside[0].Aside != second {
		t.Fatalf("in use %d, aside %d", len(inUse), len(aside))
	}
	// It is still there for a role that went out with it.
	if c, err := s.CV(first); err != nil || c.Text != "as it was" || c.Aside != second {
		t.Fatalf("the earlier form: %v", err)
	}
	if err := s.SetCVAside(first, 0); err != nil {
		t.Fatal(err)
	}
	if inUse, _ = s.CVs(); len(inUse) != 2 {
		t.Fatalf("back in use: %d", len(inUse))
	}
	if err := s.SetCVAside(99, 1); err != ErrNotFound {
		t.Fatalf("a CV that is not there: %v", err)
	}
}
