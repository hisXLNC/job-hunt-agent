package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func quickSeal(password string) Seal {
	s := NewSeal("x")
	s.Time, s.Memory, s.Lanes = 1, 8<<10, 1
	s.Key = s.keyOf(password)
	return s
}

func TestASealedFileOpensOnlyWholeAndWithItsPassword(t *testing.T) {
	dir := t.TempDir()
	in, sealed, out := filepath.Join(dir, "in"), filepath.Join(dir, "sealed"), filepath.Join(dir, "out")
	s := quickSeal("four plain words here")
	for _, n := range []int{0, 1, sealPiece - 1, sealPiece, sealPiece + 1, 3*sealPiece + 17} {
		text := bytes.Repeat([]byte("abcdefg"), n/7+1)[:n]
		os.WriteFile(in, text, 0o600)
		if err := SealFile(in, sealed, s); err != nil {
			t.Fatal(n, err)
		}
		if !Sealed(sealed) || Sealed(in) || !s.Opens(sealed) {
			t.Fatal(n, "not seen as sealed")
		}
		if b, _ := os.ReadFile(sealed); n > 20 && bytes.Contains(b, text[:20]) {
			t.Fatal(n, "readable")
		}
		// Another computer: only the password and the file.
		s2, err := With(sealed, "four plain words here")
		if err != nil {
			t.Fatal(err)
		}
		if err := OpenFile(sealed, out, s2); err != nil {
			t.Fatal(n, err)
		}
		if b, _ := os.ReadFile(out); !bytes.Equal(b, text) {
			t.Fatal(n, "came back different")
		}
	}
	os.Remove(out)
	if wrong, _ := With(sealed, "Four plain words here"); !errors.Is(OpenFile(sealed, out, wrong), ErrPassword) {
		t.Error("a wrong password")
	}
	if err := OpenFile(sealed, out, Seal{}); !errors.Is(err, ErrSealed) {
		t.Errorf("no password: %v", err)
	}
	b, _ := os.ReadFile(sealed)
	piece := sealPiece + 16
	for what, bad := range map[string][]byte{
		"a changed letter":    append(append([]byte(nil), b[:headLen+5]...), append([]byte{b[headLen+5] ^ 1}, b[headLen+6:]...)...),
		"the end cut off":     b[:headLen+2*piece],
		"half a piece gone":   b[:len(b)-9],
		"two pieces swapped":  append(append(append(append([]byte(nil), b[:headLen]...), b[headLen+piece:headLen+2*piece]...), b[headLen:headLen+piece]...), b[headLen+2*piece:]...),
		"something added":     append(append([]byte(nil), b...), 1, 2, 3),
		"only the start":      b[:headLen-3],
		"a key made too slow": append(append(append([]byte(nil), b[:len(sealMagic)+saltLen]...), 0xff, 0xff, 0xff, 0xff), b[len(sealMagic)+saltLen+4:]...),
	} {
		os.WriteFile(sealed, bad, 0o600)
		if err := OpenFile(sealed, out, s); err == nil {
			t.Errorf("%s went unnoticed", what)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%s: something was written", what)
		}
		if left, _ := filepath.Glob(filepath.Join(dir, "*.part")); len(left) > 0 {
			t.Errorf("%s: left behind %v", what, left)
		}
	}
}

func TestCopiesAreSealedOnceThereIsAPassword(t *testing.T) {
	openedWith(t, account("sam"))
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "jobhunt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.SaveProfile(Profile{Name: "Sam Rivera of the test"})
	copies := filepath.Join(dir, "copies")
	os.Mkdir(copies, 0o700)
	dst := filepath.Join(copies, "a.db")
	seal := quickSeal("pw")
	if err := s.SetCopySeal(seal); err != nil {
		t.Fatal(err)
	}
	if got := s.CopySeal(); got.Key != seal.Key || !got.Is("pw") || got.Is("pq") {
		t.Fatalf("%+v", got)
	}
	if err := s.Backup(dst); err != nil {
		t.Fatal(err)
	}
	if f := inFiles(t, copies, "Sam Rivera of the test"); f != "" {
		t.Errorf("%s can be read", f)
	}
	if err := Check(dst); !errors.Is(err, ErrSealed) {
		t.Errorf("check: %v", err)
	}
	if had, err := CleanCopy(dst); had || err != nil {
		t.Errorf("clean: %v %v", had, err)
	}
	open := filepath.Join(dir, "open.db")
	if err := OpenFile(dst, open, seal); err != nil {
		t.Fatal(err)
	}
	c, err := Open(open)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if c.Profile().Name != "Sam Rivera of the test" || c.CopySeal().Key != "" || !c.CopySeal().On {
		t.Errorf("%q %+v", c.Profile().Name, c.CopySeal())
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.part")); len(left) > 0 {
		t.Errorf("left behind %v", left)
	}
	// Without the key (the data came to another account) no copy is made in the clear.
	if err := c.Backup(filepath.Join(copies, "b.db")); err == nil || !strings.Contains(err.Error(), "typed again") {
		t.Errorf("without the key: %v", err)
	}
	if f := inFiles(t, copies, "Sam Rivera of the test"); f != "" {
		t.Errorf("%s can be read", f)
	}
}
