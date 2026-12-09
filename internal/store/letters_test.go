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
