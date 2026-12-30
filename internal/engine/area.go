package engine

import (
	"context"
	"strings"
	"time"

	"jobhunt/internal/brain"
	"jobhunt/internal/place"
	"jobhunt/internal/store"
	"jobhunt/internal/trace"
)

// The towns around the person's city. Job Hunt has a list for the larger
// cities of a few countries (metros); for any other it asks Claude once and
// keeps the answer, so that a person in Lyon or Kuwait City sees jobs in the
// suburbs too.

const areaTowns, areaMiles = 40, 60 // the most of each that is believed

// Country is the country the person works in, two letters, or "".
func (e *Engine) Country() string { return searchCountry(e.S.Profile()) }

// metroIn is what is built in about a city, by its lower case name.
func metroIn(city, country string) metro {
	if m, ok := metros[city]; ok && (country == "" || m.In == country) {
		return m
	}
	return metro{}
}

// metroOf is the job market of the person's city, and whether it is known.
func metroOf(p store.Profile) (metro, bool) {
	city, country := cityOf(p), searchCountry(p)
	if m := metroIn(city, country); len(m.Towns) > 0 {
		return m, true
	}
	if a := p.Area; a != nil && a.City == city && a.Country == country && len(a.Towns) > 0 {
		return metro{In: country, Towns: a.Towns, Region: a.Region, Miles: a.Miles}, true
	}
	return metro{}, false
}

// learnArea asks for the towns around the person's city when neither list has
// it. Once for each city; after a failure, again the next day.
func (e *Engine) learnArea(ctx context.Context) {
	p := e.S.Profile()
	city, country := cityOf(p), searchCountry(p)
	if city == "" || e.LLM().Engine == "" || e.doneForToday() {
		return
	}
	if _, known := metroOf(p); known {
		return
	}
	now := e.Now().Unix()
	if a := p.Area; a != nil && a.City == city && a.Country == country && (a.Asked || now-a.At < 86400) {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	kept := store.Area{City: city, Country: country, At: now}
	says, err := e.brain.Area(ctx, brain.AreaAsk{City: p.City, Country: p.Country})
	if err != nil {
		trace.Log("search", "the towns around %s: %v", p.City, err)
	} else {
		kept.Asked = true
		kept.Towns, kept.Region, kept.Miles = areaFrom(city, says)
	}
	e.S.Set(store.AreaKey, kept)
}

// areaFrom keeps what can be used of an answer: lower case names, the city
// itself first, and ~ before a town that shares its name with another place.
func areaFrom(city string, says brain.AreaSays) (towns, region []string, miles int) {
	if !says.Known {
		return nil, nil, 0
	}
	shared := map[string]bool{}
	for _, t := range says.Shared {
		shared[place.Words(t)] = true
	}
	seen := map[string]bool{}
	add := func(t string) {
		t = place.Words(t)
		if n := len([]rune(t)); n < 2 || n > 40 || seen[t] || len(towns) >= areaTowns || place.Code(t) != "" && t != city {
			return
		}
		seen[t] = true
		if (shared[t] || len([]rune(t)) < 4) && t != city {
			t = "~" + t
		}
		towns = append(towns, t)
	}
	add(city)
	for _, t := range says.Towns {
		add(t)
	}
	for _, r := range says.Region {
		if r = strings.ToLower(strings.Join(strings.Fields(r), " ")); r != "" && len(r) <= 40 && len(region) < 6 {
			region = append(region, r)
		}
	}
	return towns, region, min(max(says.Miles, 0), areaMiles)
}
