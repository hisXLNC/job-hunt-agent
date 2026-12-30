package sources

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// The proxy the hidden browser goes through refuses this computer and the
// local network, by name or by number, for plain pages and for tunnels.
func TestGuardProxyRefusesPrivateAddresses(t *testing.T) {
	secret := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "the router's settings") }))
	defer secret.Close()
	addr, stop, err := guardProxy()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	pu, _ := url.Parse("http://" + addr)
	c := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(pu)}}
	port := secret.URL[strings.LastIndex(secret.URL, ":"):]
	for _, target := range []string{secret.URL, "http://localhost" + port, "http://[::1]" + port, "http://192.168.1.1/", "http://169.254.169.254/latest/meta-data/"} {
		resp, err := c.Get(target)
		if err != nil {
			continue
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s was fetched: %d", target, resp.StatusCode)
		}
		resp.Body.Close()
	}
	// A tunnel, as the browser opens for https.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	host := strings.TrimPrefix(secret.URL, "http://")
	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", host, host)
	line, _ := bufio.NewReader(conn).ReadString('\n')
	if !strings.Contains(line, "403") {
		t.Errorf("a tunnel to this computer was opened: %q", line)
	}
}

// What it does let through arrives whole.
func TestGuardProxyPassesWhatItAllows(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "a job posting") }))
	defer site.Close()
	addr, stop, err := guardProxyWith((&net.Dialer{}).DialContext) // stands in for a public address
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	pu, _ := url.Parse("http://" + addr)
	c := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(pu)}}
	req, _ := http.NewRequest("GET", strings.Replace(site.URL, "127.0.0.1", "localhost", 1), nil)
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b := make([]byte, 64)
	n, _ := resp.Body.Read(b)
	if resp.StatusCode != 200 || string(b[:n]) != "a job posting" {
		t.Fatalf("got %d %q", resp.StatusCode, b[:n])
	}
}
