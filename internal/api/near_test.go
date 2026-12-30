package api

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

// The phone's door answers the home network and Tailscale, never the internet.
func TestThePhonesDoorIsShutToTheInternet(t *testing.T) {
	campus := []netip.Prefix{netip.MustParsePrefix("131.107.0.0/16"), netip.MustParsePrefix("0.0.0.0/0")}
	for addr, want := range map[string]bool{
		"127.0.0.1": true, "192.168.1.20": true, "10.0.0.7": true, "172.20.10.2": true, "169.254.9.9": true,
		"100.101.102.103": true, "::ffff:192.168.1.20": true,
		"131.107.4.4": true, // the network this computer is on itself
		"8.8.8.8":     false, "100.128.0.1": false, "172.32.0.1": false, "2001:4860:4860::8888": false,
	} {
		if got := near(netip.MustParseAddr(addr), campus); got != want {
			t.Errorf("near(%s) = %v", addr, got)
		}
	}
	h := nearOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("in")) }))
	for from, code := range map[string]int{"192.168.1.20:5000": 200, "8.8.8.8:5000": 403, "nonsense": 403} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = from
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Errorf("from %s: %d", from, w.Code)
		}
	}
	// The door itself: a phone here gets the page, the internet nothing.
	srv, _ := newServer(t)
	srv.E.S.Set("phoneaccess", map[string]any{"on": true})
	door := srv.phoneServer().Handler
	for from, shut := range map[string]bool{"192.168.1.20:5000": false, "8.8.8.8:5000": true} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = from
		w := httptest.NewRecorder()
		door.ServeHTTP(w, r)
		if got := w.Code == http.StatusForbidden && w.Body.String() == "not here\n"; got != shut {
			t.Errorf("the phone's door from %s: %d %.60q", from, w.Code, w.Body.String())
		}
	}
	for _, p := range ownNetworks() {
		if !p.IsValid() || p.Addr().Is4() && p.Bits() > 32 {
			t.Errorf("misread one of this computer's networks: %v", p)
		}
	}
}
