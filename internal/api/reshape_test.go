package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// A CV with a long list of competencies, so there is something to say again.
const listCV = `Sam Rivera
Toronto, Canada | sam@example.com

Summary
Finance manager with ten years of experience running the month-end close.

Experience

Finance Manager
Northwind Group, Toronto
2019 - Present
- Managed a team of analysts
- Ran the month-end close for a group of 14 companies in SAP
- Built the reporting pack the board reads every month in Power BI

Senior Accountant
Contoso Advisory, Toronto
2015 - 2019
- Prepared monthly accounts and reconciliations for clients in retail and logistics

Accounts Clerk
Tailspin Traders, Toronto
2010 - 2013
- Entered supplier invoices

Education
Bachelor of Commerce, Accounting
University of Toronto
2006 - 2010

Skills
Month-end close, SAP, Power BI, Excel, team leadership, vendor management
`

func TestACVSaidAgainThroughTheInterface(t *testing.T) {
	srv, h := newServer(t)
	c, _, err := srv.E.AddCV(context.Background(), "Sam Rivera CV.txt", []byte(listCV))
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/api/cvs/%d", c.ID)
	get := func(path string, into any) {
		t.Helper()
		w := do(h, call{path: path})
		if w.Code != 200 {
			t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
		}
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
	}
	type look struct {
		CV       struct{ ID, Aside int64 }
		Has      bool
		Building bool
		Made     int64
		Doc      struct {
			Parts []struct {
				ID, Kind, Title string
				Off             bool
			}
		}
	}
	var l look
	if get(base+"/reshape", &l); l.Has || l.Building {
		t.Fatalf("before anything: %+v", l)
	}
	if code, body := post(h, base+"/reshape/apply", ""); code != 404 {
		t.Fatalf("a new form made from nothing: %d %s", code, body)
	}
	if code, body := post(h, base+"/reshape", ""); code != 200 {
		t.Fatalf("start: %d %s", code, body)
	}
	for i := 0; srv.E.Reshaping(c.ID); i++ {
		if i > 500 {
			t.Fatal("never finished")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if get(base+"/reshape", &l); !l.Has || len(l.Doc.Parts) < 3 || l.Made != 0 {
		t.Fatalf("proposed: %+v", l)
	}
	old := -1
	for i, p := range l.Doc.Parts {
		if p.Kind == "old" {
			old = i
		}
	}
	if old < 0 || !strings.HasPrefix(l.Doc.Parts[old].Title, "Accounts Clerk") {
		t.Fatalf("the job that ended long ago is not offered to be left off: %+v", l.Doc.Parts)
	}
	// Switched off, the old job stays on the new form.
	if code, body := post(h, base+"/reshape/part", fmt.Sprintf(`{"index":%d,"off":true}`, old)); code != 200 {
		t.Fatalf("switch: %d %s", code, body)
	}
	if code, _ := post(h, base+"/reshape/part", `{"index":99,"off":true}`); code != 404 {
		t.Fatalf("a part that is not there: %d", code)
	}
	code, body := post(h, base+"/reshape/apply", "")
	var made struct{ ID int64 }
	json.Unmarshal([]byte(body), &made)
	if code != 200 || made.ID == 0 || made.ID == c.ID {
		t.Fatalf("apply: %d %s", code, body)
	}
	var you struct {
		CVs     []struct{ ID int64 } `json:"cvs"`
		Earlier []struct {
			ID, Aside int64
			Name      string
			Text      string
		} `json:"earlier"`
	}
	get("/api/you", &you)
	if len(you.CVs) != 1 || you.CVs[0].ID != made.ID || len(you.Earlier) != 1 || you.Earlier[0].ID != c.ID || you.Earlier[0].Aside != made.ID || you.Earlier[0].Text != "" {
		t.Fatalf("you: %+v", you)
	}
	if w := do(h, call{path: fmt.Sprintf("/api/cvs/%d", made.ID)}); !strings.Contains(w.Body.String(), "Tailspin") {
		t.Errorf("the job kept on is gone: %s", w.Body)
	}
	if get(base+"/reshape", &l); l.CV.Aside != made.ID || l.Made != made.ID {
		t.Fatalf("after: %+v", l)
	}
	// The earlier form is not said again, and can be gone back to.
	if code, body := post(h, base+"/reshape", ""); code != 400 || !strings.Contains(body, "earlier form") {
		t.Fatalf("an earlier form said again: %d %s", code, body)
	}
	if code, body := post(h, base+"/again", ""); code != 200 {
		t.Fatalf("back: %d %s", code, body)
	}
	if get("/api/you", &you); len(you.CVs) != 1 || you.CVs[0].ID != c.ID || len(you.Earlier) != 1 || you.Earlier[0].ID != made.ID {
		t.Fatalf("after going back: %+v", you)
	}
	l = look{}
	if get(base+"/reshape", &l); l.Made != 0 || !l.Has {
		t.Fatalf("a form set aside is not the one made: %+v", l)
	}
}
