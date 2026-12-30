package sources

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestParseCareers(t *testing.T) {
	var items []map[string]any
	json.Unmarshal([]byte(`[
	 {"id":2012345678,"title":"Indirect Tax Manager","organization":"Maple Bank","url":"https://maplebank.wd3.myworkdayjobs.com/careers/job/1","date_posted":"2026-12-20T09:00:00","locations_normalized":["Toronto, Ontario, Canada"],"description_text":"Own the tax engine.","ai_salary_currency":"CAD","ai_salary_min_value":110000,"ai_salary_max_value":130000,"ai_salary_unit_text":"YEAR","ai_work_arrangement":"Hybrid"},
	 {"id":2012345678,"title":"Indirect Tax Manager","url":"https://maplebank.example/again"},
	 {"id":7,"title":"Bad link","url":"javascript:alert(1)"}
	]`), &items)
	got := parseCareers(items)
	if len(got) != 1 {
		t.Fatalf("%+v", got)
	}
	p := got[0]
	if p.Key != "careerfeed:2012345678" || p.Source != "careerfeed" || p.Company != "Maple Bank" || p.Location != "Toronto, Ontario, Canada" || p.Workplace != "hybrid" || p.PostedAt.IsZero() || p.Pay == "" || !p.NeedsDetail {
		t.Fatalf("%+v", p)
	}
	t.Log(p.Pay)
}

// A run that ran out of time was still paid for: what it had found is kept,
// and the search says it stopped.
func TestAStoppedRunKeepsWhatItFound(t *testing.T) {
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/datasets/ds1/items" {
			io.WriteString(w, `[{"title":"Tax Manager","link":"https://ca.linkedin.com/jobs/view/4012345678","companyName":"Maple Bank"}]`)
			return
		}
		io.WriteString(w, `{"data":{"id":"run1","status":"TIMED-OUT","defaultDatasetId":"ds1"}}`)
	}), "apify")
	posts, err := c.FindKeyed(context.Background(), "apify", Keys{Apify: "x"}, Query{Keywords: "tax manager"})
	if err == nil || len(posts) != 1 {
		t.Fatalf("%d postings, %v", len(posts), err)
	}
}
