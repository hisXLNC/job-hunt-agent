package jobhunt

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The code is public. Everybody in it is made up: an e-mail address or a
// phone number in a test, a mock-up or a comment is one nobody can have
// (example.com, .example, 555 01xx), a computer's folder names no real
// person, and nothing that opens an account is in it.

var (
	mailRe  = regexp.MustCompile(`[A-Za-z0-9._%+-]+@((?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,})`)
	phoneRe = regexp.MustCompile(`(?:^|[^\d.])((?:\+?\d{1,3}[ .-]?)?\(?\d{3}\)?[ .-]\d{3}[ .-]\d{4})(?:$|\D)`)
	fakeRe  = regexp.MustCompile(`555[ .-]01\d\d$`)
	homeRe  = regexp.MustCompile(`(?:(?i:C:\\{1,2}Users\\{1,2})|/Users/|/home/)([A-Za-z0-9._ -]+)`)
	keyRe   = regexp.MustCompile(`sk-ant-[a-z0-9]+-[A-Za-z0-9_-]{40,}|AIza[0-9A-Za-z_-]{35}|ghp_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{60,}|GOCSPX-[A-Za-z0-9_-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----`)
)

// Addresses that are a job site's or an employer's own, in the tests that read their mail.
var companies = map[string]bool{
	"linkedin.com": true, "notlinkedin.com": true, "indeed.com": true, "jobalert.indeed.com": true, "match.indeed.com": true,
	"glassdoor.com": true, "ziprecruiter.com": true, "greenhouse.io": true, "mail.workopolis.com": true, "eluta.ca": true,
	"us.greenhouse-mail.io": true, "myworkday.com": true,
	"jobbank.gc.ca": true, "guichetemplois.gc.ca": true, "ontario.ca": true, "rbc.com": true, "company.com": true,
}

// About what is wrong with a text, "" for nothing.
func givesAway(text string) string {
	for _, m := range mailRe.FindAllStringSubmatch(text, -1) {
		d := strings.ToLower(m[1])
		// Made-up employers whose names are written slightly wrong on purpose (doubt_test.go).
		if strings.HasPrefix(d, "harbo") || strings.HasPrefix(d, "habrourfront") || strings.HasPrefix(d, "mail.harbo") || strings.HasPrefix(d, "northl") || strings.HasPrefix(d, "eu.northl") || d == "xn--harbourfrntbank-9ib.com" {
			continue
		}
		if companies[d] || strings.HasPrefix(d, "example.") || strings.HasSuffix(d, ".example") || strings.HasSuffix(d, ".test") {
			continue
		}
		return "an e-mail address at " + d
	}
	for _, m := range phoneRe.FindAllStringSubmatch(text, -1) {
		if !fakeRe.MatchString(m[1]) {
			return "a phone number ending in " + m[1][len(m[1])-4:]
		}
	}
	for _, m := range homeRe.FindAllStringSubmatch(text, -1) {
		switch strings.ToLower(strings.TrimSpace(m[1])) {
		case "you", "sam", "a person":
		default:
			return "a folder called " + m[1]
		}
	}
	if keyRe.MatchString(text) {
		return "something that looks like a real key"
	}
	return ""
}

func TestNobodyRealIsInThePublicCode(t *testing.T) {
	for text, bad := range map[string]bool{
		"write to jane.q.public" + "@" + "gmail.com": true, "call +1 416 " + "867 5309": true, `C:\Users\` + `jane\Desktop`: true,
		"sam@example.com, +1 (416) 555-0199": false, `C:\Users\you\Documents`: false, "26.12.65 at 127.0.0.1": false,
	} {
		if got := givesAway(text); (got != "") != bad {
			t.Errorf("%q: %q", text, got)
		}
	}
	read := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "dist", "tmp":
				return filepath.SkipDir
			}
			return nil
		}
		if path == "public_test.go" || path == "go.sum" || path == ".git" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 {
			return nil // a picture, a typeface, a program
		}
		read++
		if got := givesAway(string(data)); got != "" {
			t.Errorf("%s holds %s. The code is public: use a made-up one (example.com, 555 01xx).", filepath.ToSlash(path), got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if read < 200 {
		t.Fatalf("only %d files were read", read)
	}
}
