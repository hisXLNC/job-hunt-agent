package sources

import "strings"

// homes are the websites of large employers whose name doesn't lead to them:
// the name isn't in the address ("Royal Bank of Canada" is rbc.com), or the
// company lookup doesn't know it or knows another company by that name. The
// addresses were checked on 30 December 2026. They cost no request to anyone. Names are written as nameKey leaves them: lower case, without
// "Inc.", "Group", "The" and the like.
var homes = map[string]string{}

func init() {
	for domain, names := range map[string]string{
		// Banks, insurers and investors
		"rbc.com":               "rbc, royal bank of canada, royal bank, rbc royal bank",
		"td.com":                "td, td bank, toronto dominion bank, td canada trust",
		"bmo.com":               "bmo, bmo financial, bank of montreal",
		"cibc.com":              "cibc, canadian imperial bank of commerce",
		"scotiabank.com":        "scotiabank, bank of nova scotia",
		"nbc.ca":                "national bank of canada, national bank",
		"laurentianbank.ca":     "laurentian bank, laurentian bank of canada",
		"equitablebank.ca":      "equitable bank, eq bank, eqb",
		"intact.ca":             "intact, intact financial, intact insurance",
		"definityfinancial.com": "definity, definity financial",
		"cooperators.ca":        "co operators, cooperators",
		"fidelity.ca":           "fidelity canada, fidelity investments canada",
		"questrade.com":         "questrade, questrade financial",
		"imcoinvest.com":        "imco, investment management of ontario",
		"investpsp.com":         "psp investments, public sector pension investment board",
		"cdpq.com":              "cdpq, la caisse, caisse de dépôt et placement du québec",
		"aimco.ca":              "aimco, alberta investment management",
		"hoopp.com":             "hoopp, healthcare of ontario pension plan",
		"bdc.ca":                "bdc, business development bank of canada",
		"tmx.com":               "tmx, toronto stock exchange",
		"brookfield.com":        "brookfield, brookfield asset management",
		"jpmorganchase.com":     "jpmorgan, jp morgan, jpmorganchase, jpmorgan chase",
		"goldmansachs.com":      "goldman sachs",
		"bankofamerica.com":     "bank of america",
		"utam.utoronto.ca":      "utam, university of toronto asset management",
		// Regulators and governments
		"canada.ca": "government of canada, canada revenue agency, cra, employment and social development canada, department of finance canada, finance canada, " +
			"treasury board of canada secretariat, treasury board secretariat of canada, public services and procurement canada, shared services canada, " +
			"innovation science and economic development canada, health canada, public health agency of canada, global affairs canada, " +
			"immigration refugees and citizenship canada, canada border services agency, transport canada, environment and climate change canada, " +
			"department of national defence, public safety canada, canadian heritage, service canada",
		"ontario.ca":               "ontario public service, government of ontario, ontario government, province of ontario",
		"osc.ca":                   "osc, ontario securities commission",
		"osfi-bsif.gc.ca":          "osfi, office of superintendent of financial institutions, office of superintendent of financial institutions canada",
		"cdic.ca":                  "cdic, canada deposit insurance",
		"ciro.ca":                  "ciro, canadian investment regulatory organization",
		"fsrao.ca":                 "fsra, financial services regulatory authority of ontario",
		"cmhc-schl.gc.ca":          "cmhc, canada mortgage and housing",
		"wsib.ca":                  "wsib, workplace safety and insurance board",
		"lcbo.com":                 "lcbo, liquor control board of ontario",
		"olg.ca":                   "olg, ontario lottery and gaming",
		"infrastructureontario.ca": "infrastructure ontario",
		"mississauga.ca":           "city of mississauga",
		"brampton.ca":              "city of brampton",
		"markham.ca":               "city of markham",
		"vaughan.ca":               "city of vaughan",
		"halton.ca":                "halton region, regional municipality of halton",
		"durham.ca":                "durham region, region of durham, regional municipality of durham",
		"cpaontario.ca":            "cpa ontario, chartered professional accountants of ontario",
		// Energy, transport and telecoms
		"opg.com":              "opg, ontario power generation",
		"ieso.ca":              "ieso, independent electricity system operator",
		"torontohydro.com":     "toronto hydro",
		"alectrautilities.com": "alectra, alectra utilities",
		"torontopearson.com":   "gtaa, greater toronto airports authority, toronto pearson",
		"cn.ca":                "cn, cn rail, canadian national railway",
		"cpkcr.com":            "cpkc, canadian pacific kansas city",
		"bell.ca":              "bell, bell canada, bce",
		// Hospitals and universities
		"sickkids.ca":          "sickkids, hospital for sick children",
		"unityhealth.to":       "unity health toronto, unity health",
		"sunnybrook.ca":        "sunnybrook, sunnybrook health sciences centre",
		"camh.ca":              "camh, centre for addiction and mental health",
		"senecapolytechnic.ca": "seneca, seneca polytechnic, seneca college",
		"humber.ca":            "humber polytechnic, humber college",
		"yorku.ca":             "york university",
		"uwaterloo.ca":         "university of waterloo",
		"uwo.ca":               "western university, university of western ontario",
		"queensu.ca":           "queen s university, queen s university at kingston",
		// Firms and recruiters
		"ryan.com":              "ryan",
		"doanegrantthornton.ca": "doane grant thornton, grant thornton canada",
		"bakertilly.ca":         "baker tilly canada",
		"rsmcanada.com":         "rsm canada",
		"procomservices.com":    "procom, procom consultants",
		"hays.com":              "hays, hays canada",
		"sisystems.com":         "s i systems",
		"teranet.ca":            "teranet",
		"weston.ca":             "george weston",
		"google.com":            "google",
		"meta.com":              "meta, meta platforms",
		"atkinsrealis.com":      "atkinsréalis, atkinsrealis, snc lavalin",
		"blakes.com":            "blake cassels and graydon, blakes",
		"indigo.ca":             "indigo, indigo books and music, chapters indigo",
		"walmart.ca":            "walmart canada",
		"wtwco.com":             "wtw, willis towers watson",
		"adp.ca":                "adp canada",
		"adp.com":               "adp",
		"workday.com":           "workday",
		"block.xyz":             "block",
		"tehn.ca":               "michael garron hospital, toronto east health network",
		"hrh.ca":                "humber river health, humber river hospital",
		"vectorinstitute.ai":    "vector institute, vector institute for artificial intelligence",
		"pg.com":                "procter and gamble, p and g",
	} {
		for _, n := range strings.Split(names, ",") {
			homes[strings.TrimSpace(n)] = domain
		}
	}
}

// HomeOf is the website of a large employer Job Hunt knows by name, or "".
// country is where the person works, two letters: "Bell" is bell.ca in Canada
// only, while RBC is rbc.com anywhere.
func HomeOf(name, country string) string {
	forms, short := nameForms(name)
	for _, f := range append(forms, short) {
		if d := homes[f]; d != "" && (country == "" || country == "CA" || !strings.HasSuffix(d, ".ca") || strings.Contains(" "+f+" ", " canada ")) {
			return d
		}
	}
	return ""
}

// TheirSite says whether a website kept for an employer may stand as its own.
func TheirSite(name, domain, country string) bool {
	return domain != "" && HomeOf(name, country) == domain || Plausible(name, domain, country)
}
