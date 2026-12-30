package sources

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strings"
	"testing"
)

func pic(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w && i < h; i++ {
		img.Set(i, i, color.RGBA{uint8(i * 7), 90, 160, 255})
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

// A site whose icon link points at nothing still shows its logo at the top
// of its page. That one is taken, and not the clients' logos further down.
func TestTheLogoASiteShowsOnItsPage(t *testing.T) {
	own, client := pic(120, 110), pic(100, 100)
	asked := []string{}
	page := `<html><head><title>NORTHLIGHT STAFFING - people first</title><link rel="icon" href="assets/images/favicon." type="image/x-icon"></head><body>
<header><a href="/"><img src="assets/image/Logo Final.png" alt="Theme name" class="logo_default"></a></header>
<section><img class="client-logo" src="/clients/harbour.png"><img class="client-logo" src="/clients/maple.png"></section></body></html>`
	c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(page))
		case "/assets/image/Logo Final.png":
			w.Write(own)
		case "/clients/harbour.png", "/clients/maple.png":
			w.Write(client)
		default:
			http.NotFound(w, r)
		}
	}), "logo")
	ctx := context.Background()
	// The usual way finds nothing: the icon named isn't there.
	if _, _, err := c.Logo(ctx, "northlightstaffing.example", ""); err == nil {
		t.Fatal("an icon was found where there is none")
	}
	b, kind, err := c.PageLogo(ctx, "northlightstaffing.example", "Northlight Staffing")
	if err != nil || kind != "image/png" || !bytes.Equal(b, own) {
		t.Fatalf("PageLogo = %d bytes, %q, %v (asked %v)", len(b), kind, err, asked)
	}
	for _, a := range asked {
		if strings.HasPrefix(a, "/clients/") {
			t.Errorf("a client's logo was fetched: %s", a)
		}
	}
	// A guessed site whose page doesn't name the employer gives nothing.
	if _, _, err := c.PageLogo(ctx, "northlightstaffing.example", "Quillfeather Bank"); err == nil {
		t.Error("someone else's page gave a logo")
	}
}

// What is taken has to suit a small square: a line of lettering doesn't,
// nor does a drawing that could carry more than a picture.
func TestOnlyAPageLogoThatSuitsASquare(t *testing.T) {
	for name, tc := range map[string]struct {
		page string
		want bool
	}{
		"lettering much wider than tall":                            {`<img class="site-logo" src="/wide.png">`, false},
		"a drawing":                                                 {`<img id="logo" src="/mark.svg">`, false},
		"a picture too small to read":                               {`<img alt="Company logo" src="/tiny.png">`, false},
		"inside something called the logo":                          {`<a class="navbar-logo" href="/"><img src="/square.png"></a>`, true},
		"the one the page declares, from another host":              {`<script type="application/ld+json">{"@type":"Organization","logo":{"@type":"ImageObject","url":"https:\/\/cdn.example\/square.png"}}</script><img class="logo" src="/wide.png">`, true},
		"a picture that is not called a logo":                       {`<img class="hero" src="/square.png">`, false},
		"a network's logo in the bar above, then the site's own":    {`<header><a href="https://www.linkedin.com/company/x"><img src="/wide.png" alt="LinkedIn logo"></a><a href="/"><img class="logo" src="/square.png"></a></header>`, true},
		"only a network's logo":                                     {`<header><img src="/square.png" alt="LinkedIn logo"></header>`, false},
		"the site's own drawn in the page, a client's further down": {`<header><a class="brand" href="/"><svg viewBox="0 0 10 10"></svg></a></header><section><img src="/square.png" alt="Harbourfront logo"></section>`, false},
		"a client's logo called so in the bar":                      {`<header><img class="client-logo" src="/square.png"></header>`, false},
		"a logo named in a script's other data":                     {`<script>window.__data={"partners":[{"logo":"https://cdn.example/square.png"}]}</script>`, false},
		"white, for a dark bar":                                     {`<header><img class="logo" src="/white.png"></header>`, false},
		"nearly twice as wide as tall":                              {`<header><img class="logo" src="/wordmark.png"></header>`, false},
		"loaded late":                                               {`<img class="logo lazy" src="data:image/gif;base64,R0lGODlhAQABAAAAACw=" data-src="/square.png">`, true},
	} {
		c := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/":
				w.Header().Set("Content-Type", "text/html")
				w.Write([]byte("<html><head><title>Quillfeather</title></head><body>" + tc.page + "</body></html>"))
			case "/wide.png":
				w.Write(pic(300, 60))
			case "/square.png":
				w.Write(pic(96, 96))
			case "/white.png":
				img := image.NewRGBA(image.Rect(0, 0, 96, 96))
				for i := 0; i < 96; i++ {
					for j := 30; j < 60; j++ {
						img.Set(i, j, color.RGBA{255, 255, 255, 255})
					}
				}
				var b bytes.Buffer
				png.Encode(&b, img)
				w.Write(b.Bytes())
			case "/wordmark.png":
				w.Write(pic(180, 100))
			case "/tiny.png":
				w.Write(pic(16, 16))
			case "/mark.svg":
				w.Header().Set("Content-Type", "image/svg+xml")
				w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="96" height="96"><script>1</script></svg>` + strings.Repeat(" ", 80)))
			default:
				http.NotFound(w, r)
			}
		}), "logo")
		_, _, err := c.PageLogo(context.Background(), "quillfeather.example", "")
		if (err == nil) != tc.want {
			t.Errorf("%s: taken = %v, want %v (%v)", name, err == nil, tc.want, err)
		}
	}
}

func TestAPicturesSize(t *testing.T) {
	if w, h := picSize(pic(120, 110)); w != 120 || h != 110 {
		t.Errorf("png: %dx%d", w, h)
	}
	// The three kinds of WebP say their size in three places.
	lossy := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 \x00\x00\x00\x00\x00\x00\x00\x9d\x01\x2a"), 0xb4, 0x00, 0x50, 0x00)
	lossless := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8L\x00\x00\x00\x00\x2f"), 0xb3, 0xc0, 0x13, 0x00)
	extended := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8X\x00\x00\x00\x00\x00\x00\x00\x00"), 0xb3, 0, 0, 0x4f, 0, 0)
	for name, b := range map[string][]byte{"lossy": lossy, "lossless": lossless, "extended": extended} {
		b = append(b, make([]byte, 8)...)
		if w, h := picSize(b); w != 180 || h != 80 {
			t.Errorf("webp, %s: %dx%d, want 180x80", name, w, h)
		}
	}
	if w, h := picSize([]byte("not a picture at all, only some words")); w != 0 || h != 0 {
		t.Errorf("words: %dx%d", w, h)
	}
}
