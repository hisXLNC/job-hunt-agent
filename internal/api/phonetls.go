package api

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// The phone's door speaks both plainly and encrypted, on the one port, so the
// address, the code and Windows' firewall rule stay the same whichever the
// person chose. The first byte tells: an encrypted connection starts with 22.
//
// With "Encrypt the connection" on, a page asked for plainly over the home
// network is sent on to the encrypted one, and a call is refused. Tailscale
// encrypts by itself, so nothing changes there.

type peeked struct {
	net.Conn
	first []byte
}

func (p *peeked) Read(b []byte) (int, error) {
	if len(p.first) > 0 {
		n := copy(b, p.first)
		p.first = p.first[n:]
		return n, nil
	}
	return p.Conn.Read(b)
}

// lane is one of the two ways in, as a listener of its own.
type lane struct {
	addr net.Addr
	in   chan net.Conn
	shut chan struct{}
	once sync.Once
}

func (l *lane) Accept() (net.Conn, error) {
	select {
	case c := <-l.in:
		return c, nil
	case <-l.shut:
		return nil, net.ErrClosed
	}
}
func (l *lane) Close() error   { l.once.Do(func() { close(l.shut) }); return nil }
func (l *lane) Addr() net.Addr { return l.addr }

// lanes sorts the connections of ln into plain and encrypted ones.
func lanes(ln net.Listener) (plain, safe *lane) {
	plain = &lane{addr: ln.Addr(), in: make(chan net.Conn), shut: make(chan struct{})}
	safe = &lane{addr: ln.Addr(), in: make(chan net.Conn), shut: make(chan struct{})}
	go func() {
		defer plain.Close()
		defer safe.Close()
		wait := make(chan struct{}, 64) // connections that say nothing can't pile up
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			select {
			case wait <- struct{}{}:
			default:
				c.Close()
				continue
			}
			go func() {
				defer func() { <-wait }()
				c.SetReadDeadline(time.Now().Add(10 * time.Second))
				b := make([]byte, 1)
				if n, err := c.Read(b); n != 1 || err != nil {
					c.Close()
					return
				}
				c.SetReadDeadline(time.Time{})
				to := plain
				if b[0] == 22 {
					to = safe
				}
				select {
				case to.in <- &peeked{c, b}:
				case <-to.shut:
					c.Close()
				}
			}()
		}
	}()
	return plain, safe
}

// servePhone answers on ln, both ways.
func (s *Server) servePhone(ln net.Listener) {
	hs := s.phoneServer()
	plain, safe := lanes(ln)
	go hs.Serve(tls.NewListener(safe, &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"},
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return s.E.PhoneCert() }}))
	hs.Serve(plain)
}

// plainOnly are the calls of the Shortcut and the add-on. They fetch by
// themselves and turn away a certificate no authority vouches for, with
// nobody to ask, so they stay plain over the home network; the pages say so.
func plainOnly(path string) bool {
	return strings.HasPrefix(path, "/shortcut/") || strings.HasPrefix(path, "/fill/") || strings.HasPrefix(path, "/api/fill/")
}

func overTailscale(r *http.Request) bool {
	ap, err := netip.ParseAddrPort(r.RemoteAddr)
	return err == nil && tailscale.Contains(ap.Addr().Unmap())
}

// safely keeps plain talk out once the person chose the encrypted one.
func (s *Server) safely(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := s.phoneAccess()
		if p.On && p.Secure && r.TLS == nil && !overTailscale(r) && !plainOnly(r.URL.Path) {
			if (r.Method == http.MethodGet || r.Method == http.MethodHead) && !strings.HasPrefix(r.URL.Path, "/api/") && hostRe.MatchString(r.Host) {
				w.Header().Set("Cache-Control", "no-store")
				http.Redirect(w, r, "https://"+r.Host+r.URL.RequestURI(), http.StatusTemporaryRedirect)
				return
			}
			writeJSON(w, http.StatusUpgradeRequired, map[string]string{"error": "The connection to your computer is encrypted now. Open Job Hunt again on this phone."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// encrypted says whether what a phone sent came over a connection nobody on
// the way could read.
func encrypted(r *http.Request) bool { return r.TLS != nil || overTailscale(r) }

func givePhoneKey(w http.ResponseWriter, r *http.Request, key string) {
	http.SetCookie(w, &http.Cookie{Name: phoneCookie, Value: key, Path: "/", MaxAge: 400 * 86400, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode})
}

// plainBase is the address the Shortcut and the add-on use from an encrypted
// page; "" when it is the page's own.
func plainBase(r *http.Request) string {
	if r.TLS == nil {
		return ""
	}
	return "http://" + r.Host
}
