package store

import (
	"bytes"
	"testing"
)

// Windows' own locker locks and gives back the same.
func TestWindowsLocksKeys(t *testing.T) {
	l := systemLocker()
	in := []byte("sk-ant-something")
	b, err := l.Lock(in)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, in) {
		t.Fatal("not locked")
	}
	if out, err := l.Unlock(b); err != nil || !bytes.Equal(out, in) {
		t.Fatalf("%q, %v", out, err)
	}
	b[len(b)-1] ^= 1
	if _, err := l.Unlock(b); err == nil {
		t.Error("a changed lock opened")
	}
}
