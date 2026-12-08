package sources

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	_ "image/gif" // the pictures a page may show as its logo
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"regexp"
	"strings"
)

// The logo an employer's own home page shows, for a site that has no icon a
// browser could use (none named, or a link to a file that isn't there). It
// is the last place looked: a site's icon is made for a small square, a
// page's logo often isn't.

var (
	// What a page says its organisation's logo is, for search engines: only in
	// the part of the page written for them, never in a script's other data.
	ldBlockRe = regexp.MustCompile(`(?is)<script[^>]+type\s*=\s*["']?application/ld\+json["']?[^>]*>(.*?)</script>`)
	ldLogoRe  = regexp.MustCompile(`(?is)"logo"\s*:\s*(?:"([^"]+)"|\{[^{}]*?"url"\s*:\s*"([^"]+)")`)
	// A picture called a logo that is someone else's: a network's, a client's, a seal.
	othersRe = regexp.MustCompile(`(?i)linkedin|facebook|twitter|instagram|youtube|tiktok|whatsapp|glassdoor|indeed|google|apple|app-?store|play-?store|trustpilot|client|customer|partner|sponsor|badge|award|certif|accredit|member|payment|visa|mastercard|paypal|flag|social`)
	imgTagRe = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	imgAttr  = regexp.MustCompile(`(?is)\b(src|data-src|data-lazy-src|class|id|alt)\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
	// The picture sits inside something called the logo: <a class="logo"><img src=…>.
	inLogoRe = regexp.MustCompile(`(?is)\b(class|id)\s*=\s*["'][^"']*logo[^"']*["'][^<]*(<(a|span|div|picture|h1)\b[^>]*>\s*)*$`)
)

// pageLogos are the addresses a page gives for its owner's logo, surest
// first: the one it declares, then the first picture called a logo in the
// bar along its top. A page's own logo is there; the logos further down are
// its clients', and one that names a network or a client is passed over.
func pageLogos(page []byte) []string {
	head := string(page)
	if len(head) > 300000 {
		head = head[:300000]
	}
	var out []string
	for _, blk := range ldBlockRe.FindAllStringSubmatch(head, 6) {
		if m := ldLogoRe.FindStringSubmatch(blk[1]); m != nil {
			out = append(out, strings.ReplaceAll(m[1]+m[2], `\/`, "/"))
			break
		}
	}
	// The top of the page: up to the end of its header, else of its menu,
	// else its first stretch.
	low := strings.ToLower(head)
	from := max(0, strings.Index(low, "<body"))
	end := strings.Index(low, "</header>")
	if end < 0 {
		end = strings.Index(low, "</nav>")
	}
	if end < 0 {
		end = min(len(head), from+12000)
	}
	head = head[:end]
	for _, loc := range imgTagRe.FindAllStringIndex(head, 40) {
		tag := head[loc[0]:loc[1]]
		at := map[string]string{}
		for _, m := range imgAttr.FindAllStringSubmatch(tag, -1) {
			at[strings.ToLower(m[1])] = m[3] + m[4] + m[5]
		}
		src := firstNonEmpty(at["src"], at["data-src"], at["data-lazy-src"])
		if strings.HasPrefix(src, "data:") {
			src = firstNonEmpty(at["data-src"], at["data-lazy-src"])
		}
		before := head[max(0, loc[0]-300):loc[0]]
		named := strings.Contains(strings.ToLower(at["class"]+" "+at["id"]+" "+at["alt"]+" "+src), "logo") || inLogoRe.MatchString(before)
		if src == "" || !named || othersRe.MatchString(at["class"]+" "+at["id"]+" "+at["alt"]+" "+src) {
			continue
		}
		out = append(out, src)
		break
	}
	return out
}

// picSize is a picture's width and height, 0 when it can't be told.
func picSize(b []byte) (w, h int) {
	if len(b) >= 30 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP" {
		switch string(b[12:16]) {
		case "VP8 ":
			return int(binary.LittleEndian.Uint16(b[26:]) & 0x3fff), int(binary.LittleEndian.Uint16(b[28:]) & 0x3fff)
		case "VP8L":
			n := binary.LittleEndian.Uint32(b[21:])
			return int(n&0x3fff) + 1, int(n>>14&0x3fff) + 1
		case "VP8X":
			return (int(b[24]) | int(b[25])<<8 | int(b[26])<<16) + 1, (int(b[27]) | int(b[28])<<8 | int(b[29])<<16) + 1
		}
		return 0, 0
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

// showsOnWhite tells whether a picture can be seen on the white tile a logo
// is drawn on. A logo made for a dark header is white on nothing, and would
// be a blank tile. A picture that can't be looked into here (a WebP that may
// be see-through) is not taken.
func showsOnWhite(b []byte) bool {
	if len(b) >= 16 && string(b[:4]) == "RIFF" {
		return string(b[12:16]) == "VP8 " // the plain kind has no see-through parts
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return false
	}
	r := img.Bounds()
	stepX, stepY := max(1, r.Dx()/64), max(1, r.Dy()/64)
	seen, dark := 0, 0
	for y := r.Min.Y; y < r.Max.Y; y += stepY {
		for x := r.Min.X; x < r.Max.X; x += stepX {
			cr, cg, cb, ca := img.At(x, y).RGBA() // each to 65535, colour already multiplied by how solid it is
			if ca < 0x2000 {
				continue
			}
			seen++
			// As it lands on white: the see-through share shows the tile.
			if lum := (cr+cg+cb)/3 + (0xffff - ca); lum < 0xe800 {
				dark++
			}
		}
	}
	return seen > 0 && dark*50 >= seen // at least a fiftieth of it is not white
}

// PageLogo fetches the logo the home page of the site at host shows. It
// takes only a picture that suits a small white square: one much wider than
// tall is a line of lettering that can't be read at that size, one that is
// white all over can't be seen, and the employer's initials say more.
//
// When mustName is given the site is only a guess, checked as Logo checks it.
func (c *Client) PageLogo(ctx context.Context, host, mustName string) ([]byte, string, error) {
	ctx = withVia(ctx, KindLogos)
	real, err := url.Parse("https://" + host + "/")
	if err != nil || OwnSite(host) == "" {
		return nil, "", errors.New("sources: not an employer's own site")
	}
	base := real.String()
	if b := c.Base["logo"]; b != "" { // tests point this at their own server
		base = b + "/"
	}
	page, final, err := c.fetch(ctx, "GET", base, "text/html", nil)
	if err != nil {
		return nil, "", err
	}
	if mustName != "" && (!pageNames(page, mustName) || parked(page, host) || final != nil && c.Base["logo"] == "" && !Belongs(OwnSite(final.String()), mustName)) {
		return nil, "", errors.New("sources: not the employer's site")
	}
	if final != nil && c.Base["logo"] == "" {
		real = final
	}
	for _, src := range pageLogos(page) {
		u, err := real.Parse(strings.TrimSpace(src))
		if err != nil || strings.Contains(strings.ToLower(u.Path), ".svg") {
			continue
		}
		b, kind, err := c.LogoFrom(ctx, u.String())
		if err != nil {
			continue
		}
		if w, h := picSize(b); w < 32 || h < 32 || 2*w > 3*h || 2*h > 3*w || !showsOnWhite(b) {
			continue
		}
		return b, kind, nil
	}
	return nil, "", errors.New("sources: the page shows no logo that could be used")
}
