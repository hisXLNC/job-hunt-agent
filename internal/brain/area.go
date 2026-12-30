package brain

import (
	"context"
	"fmt"
	"strings"

	"jobhunt/internal/llm"
)

// AreaAsk is the city a person wants to work in.
type AreaAsk struct{ City, Country string }

// AreaSays is the job market around a city.
type AreaSays struct {
	Known  bool     `json:"known"`
	Towns  []string `json:"towns"`  // the towns that are the same job market
	Shared []string `json:"shared"` // those of them that share their name with places elsewhere
	Region []string `json:"region"` // the province, state or county, as postings write it
	Miles  int      `json:"miles"`
}

var areaShape = llm.Obj("known", llm.Bool("whether you know this city"),
	"towns", llm.Arr("the city itself, its other spellings, and the towns and districts around it that belong to the same job market, at most 30", llm.Str("a name as postings write it")),
	"shared", llm.Arr("those of the towns whose name is also a well-known place elsewhere", llm.Str("a name from the list above")),
	"region", llm.Arr("the province, state, county or emirate the city is in, in full and as its usual abbreviation; empty when postings there name none", llm.Str("a name or abbreviation")),
	"miles", llm.Int("how far this job market reaches from the centre, in miles"))

// Area asks which towns count as a city, for a city Job Hunt has no list of.
// Only the city and country are sent.
func (b *Brain) Area(ctx context.Context, a AreaAsk) (AreaSays, error) {
	out, _, err := llm.JSON[AreaSays](ctx, b.LLM, llm.Request{
		Task: "area",
		System: house + `

Your task: name the towns and districts that count as the same job market as one city, so that a job posted in a suburb isn't missed and one in another city isn't shown. Include only places a person living in the city would commute to daily. If you don't know the city, say so and leave the lists empty.`,
		Prompt: fmt.Sprintf("City: %s\nCountry: %s", clip(strings.Join(strings.Fields(a.City), " "), 80), clip(strings.Join(strings.Fields(a.Country), " "), 60)),
		Schema: areaShape,
		Effort: "low",
		Input:  a,
	})
	return out, err
}

// standArea knows no city but the one in the sample tests.
func standArea(a AreaAsk) AreaSays {
	if strings.EqualFold(a.City, "Testville") {
		return AreaSays{Known: true, Towns: []string{"Testville", "Little Test", "Springfield"}, Shared: []string{"Springfield"}, Region: []string{"Testshire"}, Miles: 18}
	}
	return AreaSays{}
}
