package api

import (
	"fmt"
	"testing"

	"jobhunt/internal/store"
)

// The side panel attaches a CV and marks as applied the role this finds: a
// page of one job must never find another.
func TestAPageFindsOnlyItsOwnRole(t *testing.T) {
	srv, _ := newServer(t)
	co, _, err := srv.S.UpsertCompany(store.Company{Name: "Northwind Example Ltd"})
	if err != nil {
		t.Fatal(err)
	}
	for i, link := range []string{
		"https://ca.indeed.com/viewjob?jk=aaaaaaaaaaaaaaaa",
		"https://ca.indeed.com/viewjob?jk=bbbbbbbbbbbbbbbb",
		"https://careers.example.com/jobs?gh_jid=111111",
		"https://careers.example.com/jobs?gh_jid=333333&gh_src=abc",
		"https://hiring.example.com/requisition.jsp?org=NW&cws=1&rid=5",
		"https://hiring.example.com/requisition.jsp?org=NW&cws=1&rid=6",
		"https://www.linkedin.com/jobs/view/4012345678",
		"https://www.linkedin.com/jobs/view/tax-analyst-at-northwind-4012345699",
		"https://one.example.com/jobs/tax-analyst?utm_source=board",
		"https://all.example.com/careers",
		"https://all.example.com/careers",
		"https://odd.example.com/a_b/job",
		"https://odd.example.com/axb/job",
	} {
		if _, err := srv.S.AddRole(store.Role{CompanyID: co.ID, Company: co.Name, Title: fmt.Sprintf("Role %c", 'A'+i), Location: "Toronto, ON", Source: "x", Key: fmt.Sprint("x:", i), URL: link, Stage: "found"}); err != nil {
			t.Fatal(err)
		}
	}
	for page, want := range map[string]string{
		"https://ca.indeed.com/viewjob?jk=aaaaaaaaaaaaaaaa&from=serp&vjs=3": "Role A",
		"https://www.indeed.com/viewjob?jk=bbbbbbbbbbbbbbbb":                "Role B",
		"https://ca.indeed.com/viewjob?jk=cccccccccccccccc":                 "",
		"https://ca.indeed.com/viewjob":                                     "",
		"https://careers.example.com/jobs?gh_jid=111111&utm_source=x":       "Role C",
		"https://careers.example.com/jobs?gh_jid=222222":                    "",
		"https://careers.example.com/jobs":                                  "",
		"https://hiring.example.com/requisition.jsp?org=NW&cws=1&rid=5":     "Role E",
		"https://hiring.example.com/requisition.jsp?org=NW&cws=1&rid=7":     "",
		"https://www.linkedin.com/jobs/view/4012345678/?trk=x":              "Role G",
		"https://www.linkedin.com/jobs/search/?currentJobId=4012345678":     "Role G",
		"https://ca.linkedin.com/jobs/view/4012345699":                      "Role H",
		"https://www.linkedin.com/jobs/view/4099999999":                     "",
		"https://www.linkedin.com/jobs/search/?currentJobId=4099999999":     "",
		"https://one.example.com/jobs/tax-analyst/":                         "Role I",
		"https://all.example.com/careers":                                   "", // two jobs on one address
		"https://odd.example.com/a_b/job":                                   "Role L",
		"not a link":                                                        "",
	} {
		r, ok := srv.roleByURL(page)
		if got := r.Title; got != want || ok != (want != "") {
			t.Errorf("%s: got %q, want %q", page, got, want)
		}
	}
}
