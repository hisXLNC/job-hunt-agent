package api

import (
	"os"
	"path/filepath"
	"testing"
)

// An employer's picture can be a drawing (SVG), which can hold a script. As a
// page of its own it may run nothing and fetch nothing.
func TestAnEmployersPictureRunsNothing(t *testing.T) {
	srv, h := newServer(t)
	srv.E.Dir = t.TempDir()
	dir := filepath.Join(srv.E.Dir, "logos3")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "7"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), 0o600)
	w := do(h, call{method: "GET", path: "/api/companies/7/logo", marker: true})
	if w.Code != 200 || w.Header().Get("Content-Security-Policy") != "default-src 'none'; sandbox" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("%d %v", w.Code, w.Header())
	}
}
