package sources

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"syscall"
	"time"
)

// The browser that reads pages a plain request is turned away from follows
// redirects and loads whatever the page asks for, by itself. So everything it
// fetches goes through a small proxy of our own on this computer, which
// connects only to public addresses: a page on the internet cannot make it
// open this computer, the home router or anything else on the local network,
// whatever it redirects to and whatever its name resolves to.

// publicDialer connects only to public addresses, checked at the moment of
// connecting (after the name was looked up).
func publicDialer() *net.Dialer {
	return &net.Dialer{Timeout: 10 * time.Second, Control: func(network, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return fmt.Errorf("sources: unreadable address %q", address)
		}
		if !publicAddr(ap.Addr()) {
			return ErrPrivateAddress
		}
		return nil
	}}
}

// guardProxy starts the proxy on a free port of this computer and returns
// its address and a function that stops it.
func guardProxy() (addr string, stop func(), err error) {
	return guardProxyWith(publicDialer().DialContext)
}

func guardProxyWith(dial func(ctx context.Context, network, addr string) (net.Conn, error)) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	tr := &http.Transport{DialContext: dial, Proxy: nil, ResponseHeaderTimeout: 30 * time.Second, DisableKeepAlives: true}
	srv := &http.Server{ReadHeaderTimeout: 15 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect {
			up, err := dial(r.Context(), "tcp", r.Host)
			if err != nil {
				http.Error(w, "refused", http.StatusForbidden)
				return
			}
			defer up.Close()
			hj, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "refused", http.StatusInternalServerError)
				return
			}
			down, _, err := hj.Hijack()
			if err != nil {
				return
			}
			defer down.Close()
			down.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
			var wg sync.WaitGroup
			wg.Add(2)
			go func() { defer wg.Done(); io.Copy(up, down); up.Close() }()
			go func() { defer wg.Done(); io.Copy(down, up); down.Close() }()
			wg.Wait()
			return
		}
		if !r.URL.IsAbs() || (r.URL.Scheme != "http" && r.URL.Scheme != "https") {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		out := r.Clone(r.Context())
		out.RequestURI = ""
		out.Header.Del("Proxy-Connection")
		out.Header.Del("Proxy-Authorization")
		resp, err := tr.RoundTrip(out)
		if err != nil {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		defer resp.Body.Close()
		for k, vs := range resp.Header {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})}
	go srv.Serve(ln)
	return ln.Addr().String(), func() { srv.Close(); tr.CloseIdleConnections() }, nil
}
