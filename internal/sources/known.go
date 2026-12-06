package sources

// KnownSite is a recruiter or job site Job Hunt can be told to search with
// one click. They are suggestions: none is searched until the person turns
// it on, and any other site can be added by its address.
type KnownSite struct {
	Site
	Kind    string // "Recruiter" or "Job site"
	Country string // two letters: whose jobs it lists; "" for anywhere
	About   string
}

// Known lists them. The addresses are each site's own search page, with the
// job title and the place filled in.
var Known = []KnownSite{
	{Site{ID: "roberthalf", Name: "Robert Half", URL: "https://www.roberthalf.com/ca/en/jobs/{title-}/{place-}", Link: `/ca/en/job/`, Browser: true}, "Recruiter", "CA", "Accounting, finance, technology, marketing and administrative roles."},
	{Site{ID: "michaelpage", Name: "Michael Page", URL: "https://www.michaelpage.ca/jobs/{title-}/{place-}", Link: `/job-detail/`}, "Recruiter", "CA", "Professional and management roles."},
	{Site{ID: "randstad", Name: "Randstad", URL: "https://www.randstad.ca/jobs/q-{title-}/l-{place-}/", Link: `/jobs/[a-z0-9-]+_[a-z0-9-]+_\d+`, Browser: true}, "Recruiter", "CA", "Office, customer service, industrial and professional roles."},
	{Site{ID: "adecco", Name: "Adecco", URL: "https://www.adecco.com/en-ca/job-search?k={title}&l={place}", Link: `/job-search/[a-z0-9-]+/ca_en_[0-9_]+`, Browser: true}, "Recruiter", "CA", "Temporary and permanent jobs across industries."},
	{Site{ID: "hays", Name: "Hays", URL: "https://www.hays.ca/job-search/{title-}-jobs-in-{place-}", Link: `/job-detail/|/jobs?/[^?#]*\d{5,}`, Browser: true}, "Recruiter", "CA", "Specialist roles in technology, construction, finance and more."},
	{Site{ID: "aplin", Name: "Aplin", URL: "https://www.aplin.com/jobs/?search={title}"}, "Recruiter", "CA", "Professional, contract and permanent roles across Canada."},
	{Site{ID: "altis", Name: "Altis Recruitment", URL: "https://jobportal.altis.com/?keyword={title}", Link: `/jobs/\d+/[a-z0-9-]+`, Browser: true}, "Recruiter", "CA", "Administrative, finance, marketing and project roles."},
	{Site{ID: "lro", Name: "LRO Staffing", URL: "https://jobs.lrostaffing.com/job-listings/", Link: `/job-post/`}, "Recruiter", "CA", "Professional, administrative and government-related roles."},
	{Site{ID: "locksearch", Name: "Lock Search Group", URL: "https://www.locksearchgroup.com/opportunities/", Link: `/(?:job|opportunit(?:y|ies))/[a-z0-9-]{8,}`}, "Recruiter", "CA", "Specialised professional and senior roles."},
	{Site{ID: "jobsca", Name: "Jobs.ca", URL: "https://www.jobs.ca/jobs?q={title}&l={place}", Browser: true}, "Job site", "CA", "The Jobs.ca network, which also covers techjobs.ca and itjobs.ca."},
	{Site{ID: "techtalent", Name: "Tech Talent Canada", URL: "https://jobs.techtalent.ca/?q={title}", Link: `/j/[a-z0-9-]+-[0-9a-f]{8,}`, Browser: true}, "Job site", "CA", "Canadian technology roles."},
	{Site{ID: "talent", Name: "Talent.com", URL: "https://ca.talent.com/jobs?k={title}&l={place}", Link: `/view\?id=`, Browser: true, Title: `JobCard_title__[^"]*">([^<]+)<`, Employer: `JobCard_company__[^"]*">([^<]+)<`, Before: true}, "Job site", "CA", "Collects listings from employers' sites and other boards. Check each posting on the employer's own site before you apply."},
	{Site{ID: "wellfound", Name: "Wellfound", URL: "https://wellfound.com/role/l/{title-}/{place-}", Link: `/jobs/\d+-`, Employer: `href="/company/[^"]+"[^>]*><h2[^>]*>([^<]+)</h2>`, Before: true}, "Job site", "", "Startups. No outside recruiters: you apply to the founders and teams who are hiring."},
	{Site{ID: "dice", Name: "Dice", URL: "https://www.dice.com/jobs?q={title}&location={place}", Link: `/job-detail/`, Employer: `companyname=([^"&]+)`, Before: true}, "Job site", "", "Technology roles, mostly in the United States."},
	{Site{ID: "hiringcafe", Name: "Hiring Cafe", URL: "https://hiring.cafe/?searchState=%7B%22searchQuery%22%3A%22{title}%22%7D", Link: `/job/[a-z0-9-]+$`, Browser: true, Before: true, Title: `<span class="w-full font-bold text-start line-clamp-2">([^<]+)</span>`, Employer: `<span class="font-bold">([^<]+)</span>`}, "Job site", "", "Postings gathered from employers' own career pages, mostly in the United States. Its search takes no place."},
	{Site{ID: "jobgether", Name: "Jobgether", URL: "https://jobgether.com/search-offers", Link: `/offer/`, Employer: `href="/remote-jobs/company-[^"]*"[^>]*>([^<]+)<`, Remote: true}, "Job site", "", "Remote and flexible roles, newest first. Its list takes no job title, so the titles you search for pick from it; every role is shown as remote."},
	{Site{ID: "skipthedrive", Name: "Skip the Drive", URL: "https://www.skipthedrive.com/?s={title}", Link: `/job/[a-z0-9-]+-\d+/?$`, Employer: `company_name_display_search_results['"]>([^<]+)<`, Remote: true}, "Job site", "", "Remote roles. Every role is shown as remote; check where each may be done from."},
	{Site{ID: "nodesk", Name: "NoDesk", URL: "https://nodesk.co/remote-jobs/", Link: `/remote-jobs/[a-z0-9]+(?:-[a-z0-9]+){2,}/?$`, Employer: `</h2>\s*<h3[^>]*>([^<]+)</h3>`, Remote: true}, "Job site", "", "Remote roles at companies that work remotely, newest first. Its list takes no job title; every role is shown as remote."},
}

// KnownByID finds a suggested site.
func KnownByID(id string) (KnownSite, bool) {
	for _, k := range Known {
		if k.ID == id {
			return k, true
		}
	}
	return KnownSite{}, false
}
