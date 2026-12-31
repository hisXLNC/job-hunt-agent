package door

import (
	"net"
	"net/http"
	"runtime"
	"strings"
	"testing"
)

// The key goes only to a program of the person's own Windows account.
func TestTheKeyIsShownOnlyToTheSameAccount(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JOBHUNT_HOME", dir)
	if _, err := Open(dir); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ask := func() string {
		r, _ := http.NewRequest("POST", "http://"+ln.Addr().String()+"/api/quit", nil)
		ShowOwn(r)
		return r.Header.Get(Header)
	}
	if got := ask(); got != Key(dir) {
		t.Fatalf("this test's own listener is the same account's: %q", got)
	}
	ln.Close()
	if runtime.GOOS != "windows" {
		return
	}
	if ask() != "" {
		t.Error("nobody listens there, so nobody is shown the key")
	}
	if u, err := userOf(4); err == nil { // Windows itself
		t.Errorf("Windows' own process counts as looked at: %v", u)
	}
	// 0.0.0.0 answers on 127.0.0.1 too.
	all, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Skip(err)
	}
	defer all.Close()
	port := all.Addr().(*net.TCPAddr).Port
	if listener(port) == 0 || !mineListens(port) {
		t.Error("a listener on every address wasn't found")
	}
	if strings.Contains(ask(), Key(dir)) {
		t.Error("the closed one is still shown it")
	}
}
