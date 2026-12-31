package engine

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Time zones as people and Outlook write them. A short name can mean more
// than one place; these are the ones job mail uses.
var zoneWords = map[string]string{
	"pt": "America/Los_Angeles", "pst": "America/Los_Angeles", "pdt": "America/Los_Angeles", "pacific": "America/Los_Angeles",
	"mt": "America/Denver", "mst": "America/Denver", "mdt": "America/Denver", "mountain": "America/Denver",
	"ct": "America/Chicago", "cst": "America/Chicago", "cdt": "America/Chicago", "central": "America/Chicago",
	"et": "America/New_York", "est": "America/New_York", "edt": "America/New_York", "eastern": "America/New_York",
	"at": "America/Halifax", "ast": "America/Halifax", "adt": "America/Halifax", "atlantic": "America/Halifax",
	"nst": "America/St_Johns", "ndt": "America/St_Johns", "newfoundland": "America/St_Johns", "canada central": "America/Regina",
	"us mountain": "America/Phoenix", "alaskan": "America/Anchorage", "hawaiian": "Pacific/Honolulu",
	"gmt": "Europe/London", "bst": "Europe/London", "greenwich": "Atlantic/Reykjavik", "utc": "UTC", "coordinated universal time": "UTC",
	"cet": "Europe/Paris", "cest": "Europe/Paris", "romance": "Europe/Paris", "w. europe": "Europe/Berlin", "central europe": "Europe/Budapest", "central european": "Europe/Warsaw",
	"eet": "Europe/Athens", "eest": "Europe/Athens", "gtb": "Europe/Bucharest", "fle": "Europe/Kiev", "e. europe": "Europe/Chisinau", "turkey": "Europe/Istanbul", "russian": "Europe/Moscow",
	"egypt": "Africa/Cairo", "south africa": "Africa/Johannesburg", "w. central africa": "Africa/Lagos", "e. africa": "Africa/Nairobi", "morocco": "Africa/Casablanca",
	"arab": "Asia/Riyadh", "arabian": "Asia/Dubai", "arabic": "Asia/Baghdad", "israel": "Asia/Jerusalem", "jordan": "Asia/Amman", "middle east": "Asia/Beirut", "iran": "Asia/Tehran",
	"gst": "Asia/Dubai", "ist": "Asia/Kolkata", "india": "Asia/Kolkata", "pakistan": "Asia/Karachi", "bangladesh": "Asia/Dhaka", "se asia": "Asia/Bangkok",
	"singapore": "Asia/Singapore", "sgt": "Asia/Singapore", "china": "Asia/Shanghai", "taipei": "Asia/Taipei", "tokyo": "Asia/Tokyo", "jst": "Asia/Tokyo", "korea": "Asia/Seoul",
	"aus eastern": "Australia/Sydney", "aest": "Australia/Sydney", "aedt": "Australia/Sydney", "e. australia": "Australia/Brisbane", "cen. australia": "Australia/Adelaide", "w. australia": "Australia/Perth", "awst": "Australia/Perth",
	"new zealand": "Pacific/Auckland", "nzst": "Pacific/Auckland", "nzdt": "Pacific/Auckland",
	"e. south america": "America/Sao_Paulo", "argentina": "America/Buenos_Aires", "sa pacific": "America/Bogota", "central standard time (mexico)": "America/Mexico_City",
}

var zoneOffsetRe = regexp.MustCompile(`^(?:utc|gmt)?\s*([+-])(\d{1,2})(?::?(\d{2}))?$`)

// zoneNamed is the time zone a message or a calendar names: "America/Toronto",
// "-08:00", "PT", or "Pacific Standard Time" as Outlook writes it. nil when it
// names none that is known.
func zoneNamed(name string) *time.Location {
	name = strings.TrimSpace(strings.Trim(strings.TrimSpace(name), `"`))
	low := strings.ToLower(name)
	if low == "" || low == "local" {
		return nil
	}
	if m := zoneOffsetRe.FindStringSubmatch(low); m != nil {
		h, _ := strconv.Atoi(m[2])
		min, _ := strconv.Atoi(m[3])
		if h > 14 || min > 59 {
			return nil
		}
		off := h*3600 + min*60
		if m[1] == "-" {
			off = -off
		}
		return time.FixedZone(name, off)
	}
	id := zoneWords[low]
	for _, end := range []string{" standard time", " daylight time", " time"} {
		if id == "" {
			id = zoneWords[strings.TrimSuffix(low, end)]
		}
	}
	if id == "" {
		id = name
	}
	if l, err := time.LoadLocation(id); err == nil {
		return l
	}
	return nil
}
