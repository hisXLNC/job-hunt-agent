package api

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"jobhunt/internal/engine"
	"jobhunt/web"
)

// phoneOpen starts the phone's door on a spare port of this computer.
func phoneOpen(t *testing.T, s *Server) string {
	t.Helper()
	s.Web = web.FS
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go s.servePhone(ln)
	return ln.Addr().String()
}

// thisPhone is a phone that was told once to go on: it trusts this
// certificate and no other.
func thisPhone(t *testing.T, s *Server) *http.Client {
	t.Helper()
	c, err := s.E.PhoneCert()
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(c.Leaf)
	jar, _ := cookiejar.New(nil)
	name := c.Leaf.DNSNames[0]
	return &http.Client{Jar: jar, Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: name}},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func callPhone(t *testing.T, c *http.Client, method, url string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, nil)
	res, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func TestThePhonesDoorSpeaksBothWaysOnOnePort(t *testing.T) {
	s, _ := newServer(t)
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	at, phone := phoneOpen(t, s), thisPhone(t, s)
	for _, how := range []string{"http://", "https://"} {
		if res, _ := callPhone(t, phone, "GET", how+at+"/"); res.StatusCode != 200 {
			t.Errorf("%s answered %d", how, res.StatusCode)
		}
	}
	// A phone that never agreed to this certificate doesn't get through.
	if _, err := (&http.Client{Timeout: 5 * time.Second}).Get("https://" + at + "/"); err == nil {
		t.Error("a certificate made at home was taken without a question")
	}
}

func TestOnceEncryptedNothingOfTheirsGoesInTheOpen(t *testing.T) {
	s, _ := newServer(t)
	s.S.Set("phoneaccess", PhoneAccess{On: true, Secure: true})
	at, phone := phoneOpen(t, s), thisPhone(t, s)
	res, _ := callPhone(t, phone, "GET", "http://"+at+"/pair?c=abc")
	if res.StatusCode != http.StatusTemporaryRedirect || res.Header.Get("Location") != "https://"+at+"/pair?c=abc" {
		t.Fatalf("a plain page answered %d, on to %q", res.StatusCode, res.Header.Get("Location"))
	}
	if res, body := callPhone(t, phone, "GET", "http://"+at+"/api/today"); res.StatusCode != http.StatusUpgradeRequired || !strings.Contains(body, "encrypted now") {
		t.Fatalf("a plain call answered %d %s", res.StatusCode, body)
	}
	if res, _ := callPhone(t, phone, "POST", "http://"+at+"/pair"); res.StatusCode != http.StatusUpgradeRequired {
		t.Fatalf("a plain send answered %d", res.StatusCode)
	}
	// The Shortcut and the add-on can't use a certificate made at home.
	if res, _ := callPhone(t, phone, "GET", "http://"+at+"/shortcut/"+strings.Repeat("a", 64)+"/1.js"); res.StatusCode == http.StatusUpgradeRequired || res.StatusCode == http.StatusTemporaryRedirect {
		t.Fatalf("the Shortcut was turned away with %d", res.StatusCode)
	}

	s.phone.mu.Lock()
	s.phone.code, s.phone.codeAt = "c0de", time.Now()
	s.phone.mu.Unlock()
	res, _ = callPhone(t, phone, "GET", "https://"+at+"/pair?c=c0de")
	if len(res.Cookies()) != 1 || !res.Cookies()[0].Secure || !res.Cookies()[0].HttpOnly {
		t.Fatalf("the phone's key could go out in the open: %v", res.Cookies())
	}
	if d := s.phoneAccess().Devices; len(d) != 1 || !d[0].Safe {
		t.Fatalf("paired as %+v", d)
	}
	if res, _ := callPhone(t, phone, "GET", "https://"+at+"/api/today"); res.StatusCode != 200 {
		t.Fatalf("the paired phone got %d", res.StatusCode)
	}
}

func TestTurningEncryptionOnEndsKeysThatWentInTheOpen(t *testing.T) {
	s, h := newServer(t)
	s.S.Set("phoneaccess", PhoneAccess{Devices: []PhoneDevice{{ID: "a", Name: "Over Wi-Fi", Hash: "x"}, {ID: "b", Name: "Over Tailscale", Hash: "y", Safe: true}}})
	if w := do(h, call{method: "PUT", path: "/api/phoneaccess", body: `{"secure":true}`, marker: true}); w.Code != 200 || !strings.Contains(w.Body.String(), `"secure":true`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	p := s.phoneAccess()
	if p.On || !p.Secure || len(p.Devices) != 1 || p.Devices[0].ID != "b" {
		t.Fatalf("kept %+v", p)
	}
	if w := do(h, call{method: "PUT", path: "/api/phoneaccess", body: `{"secure":false}`, marker: true}); w.Code != 200 || s.phoneAccess().Secure {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// Tailscale encrypts by itself and its addresses can't be guessed at from the
// home network, so a phone there keeps its plain address.
func TestTailscaleStaysAsItIs(t *testing.T) {
	s, _ := newServer(t)
	s.S.Set("phoneaccess", PhoneAccess{On: true, Secure: true})
	h := s.safely(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for from, want := range map[string]int{"100.101.102.103:5000": 204, "192.168.1.9:5000": 307, "100.200.1.1:5000": 307, "nonsense": 307} {
		r, _ := http.NewRequest("GET", "/", nil)
		r.Host, r.RemoteAddr = "192.168.1.20:47701", from
		w := &codeOnly{h: http.Header{}}
		h.ServeHTTP(w, r)
		if w.code != want {
			t.Errorf("from %s: %d, want %d", from, w.code, want)
		}
	}
}

type codeOnly struct {
	h    http.Header
	code int
}

func (c *codeOnly) Header() http.Header { return c.h }
func (c *codeOnly) WriteHeader(n int)   { c.code = n }
func (c *codeOnly) Write(b []byte) (int, error) {
	if c.code == 0 {
		c.code = 200
	}
	return len(b), nil
}

// Connections that say nothing can't hold the door shut for the others.
func TestSilentConnectionsDontBlockThePhone(t *testing.T) {
	s, _ := newServer(t)
	s.S.Set("phoneaccess", PhoneAccess{On: true})
	at := phoneOpen(t, s)
	for i := 0; i < 20; i++ {
		c, err := net.Dial("tcp4", at)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
	}
	c, err := net.Dial("tcp4", at)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	fmt.Fprintf(c, "GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", at)
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || !strings.Contains(line, "200") {
		t.Fatalf("%q %v", line, err)
	}
}

func TestTheCertificateIsThisComputersOnlyAndLasts(t *testing.T) {
	s, _ := newServer(t)
	a, err := s.E.PhoneCert()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.E.PhoneCert()
	if engine.Fingerprint(a) != engine.Fingerprint(b) || len(engine.Fingerprint(a)) != 23 {
		t.Fatalf("%q then %q", engine.Fingerprint(a), engine.Fingerprint(b))
	}
	if a.Leaf.IsCA || a.Leaf.KeyUsage&x509.KeyUsageCertSign != 0 {
		t.Fatal("it could vouch for other sites")
	}
	if d := a.Leaf.NotAfter.Sub(a.Leaf.NotBefore); d > 825*24*time.Hour {
		t.Fatalf("phones turn away one that lasts %v", d)
	}
	now := time.Now()
	s.E.Now = func() time.Time { return now.Add(790 * 24 * time.Hour) }
	c, err := s.E.PhoneCert()
	if err != nil || engine.Fingerprint(c) == engine.Fingerprint(a) {
		t.Fatalf("one about to run out was kept: %v", err)
	}
}
