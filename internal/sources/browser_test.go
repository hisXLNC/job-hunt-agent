package sources

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

// With this set, the test program stands in for the browser: it prints what
// it was started with, one argument per line, and stops.
const fakeBrowserEnv = "JOBHUNT_TEST_FAKE_BROWSER"

func init() {
	if os.Getenv(fakeBrowserEnv) != "" {
		fmt.Println(strings.Join(os.Args[1:], "\n"))
		os.Exit(0)
	}
}

func TestHiddenPagesAreNotListedForAltTab(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeBrowserEnv, "1")
	out, err := Renderer(self, t.TempDir(), func() string { return "GB" })(context.Background(), "https://example.com/jobs")
	if err != nil {
		t.Fatal(err)
	}
	var features []string
	for _, arg := range strings.Fields(out) {
		if v, ok := strings.CutPrefix(arg, "--disable-features="); ok {
			features = append(features, v) // the browser only heeds the last one
		}
	}
	if len(features) != 1 || !strings.Contains(features[0], "msWindowTabManagerPublic") {
		t.Errorf("the browser was started with --disable-features %q", features)
	}
}
