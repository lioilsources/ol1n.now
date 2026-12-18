package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot: `go test` runs in cmd/build-site.
const repoRoot = "../.."

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func meta(slug, name, extra string) string {
	return "---\nslug: " + slug + "\nname: " + name + "\ntagline: Tagline " + name +
		"\nfeatured: false\ndesktop: Web\nmobile: android\n" + extra + "---\nPopis.\n"
}

const offersFixture = `<!-- title: Offers -->
<!-- description: Offers -->
<!-- email-user: someone -->
<!-- email-domain: example.com -->
<section class="skins">
  <div class="skin-picker" role="tablist">
    <a class="skin-chip" role="tab" href="#panel-firmy" data-skin="firmy">Firmy</a>
    <a class="skin-chip" role="tab" href="#panel-gastro" data-skin="gastro">Gastro</a>
  </div>
  <div class="skin-panel" id="panel-firmy" role="tabpanel" data-skin="firmy"><h2>Firmy</h2></div>
  <div class="skin-panel" id="panel-gastro" role="tabpanel" data-skin="gastro"><h2>Gastro</h2></div>
</section>
`

// buildFixture builds a four-app site in a temp dir with the repo's real
// templates and catalogs: alpha looks for a pilot, beta does not, gamma names
// an offer that does not exist, delta looks for one and is Czech only. The
// offers page is translated to en and de only.
func buildFixture(t *testing.T) (*builder, func(name string) string) {
	t.Helper()
	root := t.TempDir()
	write(t, root+"/assets/css/store.css", "/* css */\n")
	write(t, root+"/assets/js/store.js", "// js\n")
	write(t, root+"/apps/alpha/meta.md", meta("alpha", "Alpha", "langs: cs,en,de,sk\npilot: gastro\n"))
	write(t, root+"/apps/beta/meta.md", meta("beta", "Beta", "langs: cs,en\n"))
	write(t, root+"/apps/gamma/meta.md", meta("gamma", "Gamma", "langs: cs,en\npilot: panel-gastro\n"))
	write(t, root+"/apps/delta/meta.md", meta("delta", "Delta", "pilot: firmy\n"))
	for _, a := range []string{"alpha", "beta", "gamma", "delta"} {
		write(t, root+"/apps/"+a+"/icon.png", "png")
	}
	for _, l := range []string{"", ".en", ".de"} {
		write(t, root+"/pages/business"+l+".html", offersFixture)
	}
	tpl, err := filepath.Abs(repoRoot + "/templates")
	if err != nil {
		t.Fatal(err)
	}
	b := &builder{
		root:  root,
		dist:  root + "/dist",
		apps:  root + "/apps",
		tpl:   tpl,
		files: fileCache{m: map[string]*string{}},
		pages: map[string]string{},
	}
	b.build()
	return b, func(name string) string {
		t.Helper()
		s, err := os.ReadFile(root + "/dist/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(s)
	}
}

// hero is the app page's hero section: the only place the call-out may appear.
func hero(t *testing.T, page string) string {
	t.Helper()
	i := strings.Index(page, `<section class="app-hero">`)
	if i < 0 {
		t.Fatal("no app-hero")
	}
	j := strings.Index(page[i:], "</section>")
	return page[i : i+j]
}

func TestPilotCallOut(t *testing.T) {
	b, page := buildFixture(t)

	cases := []struct {
		file, href, hreflang, badge, cta string
	}{
		// the base language keeps the bare URL
		{"alpha.html", "business.html#gastro", "", "Hledám pilot", "Chci pilot"},
		// a language the offers are translated into gets its own version
		{"alpha.en.html", "business.en.html#gastro", "", "Seeking a pilot customer", "Request a pilot"},
		{"alpha.de.html", "business.de.html#gastro", "", "Pilotkunde gesucht", "Pilotprojekt anfragen"},
		// a language without a translation of the offers gets English, and says so
		{"alpha.sk.html", "business.en.html#gastro", ` hreflang="en"`, "Hľadám pilotného zákazníka", "Chcem pilot"},
	}
	for _, c := range cases {
		h := hero(t, page(c.file))
		wantBtn := `<a class="dl-btn pilot-cta" href="` + c.href + `"` + c.hreflang + `>` + c.cta + `</a>`
		if !strings.Contains(h, wantBtn) {
			t.Errorf("%s: want button %s in\n%s", c.file, wantBtn, h)
		}
		if !strings.Contains(h, `<span class="badge pilot">`+c.badge+`</span>`) {
			t.Errorf("%s: want badge %q in\n%s", c.file, c.badge, h)
		}
	}

	// no key, no call-out: the page of an app without `pilot:` does not change
	for _, f := range []string{"beta.html", "beta.en.html"} {
		if p := page(f); strings.Contains(p, "pilot") {
			t.Errorf("%s mentions a pilot without the key", f)
		}
	}

	// `panel-gastro` is the panel's element id, not its data-skin: store.js
	// would open the first offer, so the build refuses the link and warns once
	for _, f := range []string{"gamma.html", "gamma.en.html"} {
		if p := page(f); strings.Contains(p, "pilot") {
			t.Errorf("%s links an offer that does not exist", f)
		}
	}
	// one warning per offers page gamma would have linked (cs and en), not per build pass
	if len(b.warned) != 2 {
		t.Errorf("pilot warnings = %d, want 2: %v", len(b.warned), b.warned)
	}
	for msg := range b.warned {
		if !strings.HasPrefix(msg, `gamma: pilot: "panel-gastro" is not an offer on pages/business.`) {
			t.Errorf("unexpected warning %q", msg)
		}
	}
}

// card is the index card of one app.
func card(t *testing.T, index, slug string) string {
	t.Helper()
	for _, c := range strings.Split(index, `<a class="app-card"`)[1:] {
		c = c[:strings.Index(c, "</a>")]
		if strings.Contains(c, ` href="`+slug+`.`) {
			return c
		}
	}
	t.Fatalf("no card of %s", slug)
	return ""
}

func TestPilotBadgeOnIndexCards(t *testing.T) {
	_, page := buildFixture(t)
	cases := []struct {
		index string
		badge map[string]string // slug -> badge text, "" = none
	}{
		{"index.html", map[string]string{"alpha": "Hledám pilot", "beta": "", "gamma": "", "delta": "Hledám pilot"}},
		// delta has no English page: its Czech card still gets the index's own chrome
		{"index.en.html", map[string]string{"alpha": "Seeking a pilot customer", "beta": "", "gamma": "", "delta": "Seeking a pilot customer"}},
		{"index.sk.html", map[string]string{"alpha": "Hľadám pilotného zákazníka", "beta": "", "delta": "Hľadám pilotného zákazníka"}},
	}
	for _, c := range cases {
		idx := page(c.index)
		for slug, want := range c.badge {
			got := card(t, idx, slug)
			if want == "" {
				if strings.Contains(got, "pilot") {
					t.Errorf("%s: card of %s has a pilot badge", c.index, slug)
				}
				continue
			}
			if !strings.Contains(got, `<span class="badge pilot">`+want+`</span>`) {
				t.Errorf("%s: card of %s lacks badge %q:\n%s", c.index, slug, want, got)
			}
			// the button belongs to the app page, never to a card
			if strings.Contains(got, "pilot-cta") {
				t.Errorf("%s: card of %s carries the button", c.index, slug)
			}
		}
	}
}

func TestOffersFile(t *testing.T) {
	root := t.TempDir()
	write(t, root+"/pages/business.html", offersFixture)
	b := &builder{root: root, files: fileCache{m: map[string]*string{}}}
	// without an English page the base one is all there is
	if f, l := b.offersFile("sk"); f != "business.html" || l != base {
		t.Errorf("no translations: got %s (%s)", f, l)
	}
	write(t, root+"/pages/business.en.html", offersFixture)
	write(t, root+"/pages/business.pt-BR.html", offersFixture)
	for lang, want := range map[string][2]string{
		"cs":    {"business.html", "cs"},
		"en":    {"business.en.html", "en"},
		"pt-BR": {"business.pt-BR.html", "pt-BR"},
		"pt-PT": {"business.en.html", "en"},
		"ar":    {"business.en.html", "en"},
	} {
		if f, l := b.offersFile(lang); f != want[0] || l != want[1] {
			t.Errorf("%s: got %s (%s), want %s (%s)", lang, f, l, want[0], want[1])
		}
	}
	if !b.offerKnown("business.html", "gastro") || b.offerKnown("business.html", "panel-gastro") || b.offerKnown("business.html", "hry") {
		t.Error("offerKnown must match the data-skin of a panel, nothing else")
	}
}

// ---- the repo's own data ----

func catalogKeys(t *testing.T, path string) map[string]string {
	t.Helper()
	s, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, line := range readLines(string(s)) {
		kv := bashRead(line, "\t", 2)
		if kv[0] == "" || strings.HasPrefix(kv[0], "#") {
			continue
		}
		m[kv[0]] = kv[1]
	}
	return m
}

// A new chrome key goes into all 45 catalogs (CLAUDE.md, Invariants).
func TestCatalogsComplete(t *testing.T) {
	dir := repoRoot + "/templates/i18n"
	files := glob(dir, ".tsv")
	if len(files) != 45 {
		t.Fatalf("%d catalogs, want 45", len(files))
	}
	baseKeys := catalogKeys(t, dir+"/"+base+".tsv")
	for _, k := range []string{"badge.pilot", "pilot.cta"} {
		if baseKeys[k] == "" {
			t.Fatalf("%s.tsv lacks %s", base, k)
		}
	}
	for _, f := range files {
		have := catalogKeys(t, f)
		for k := range baseKeys {
			if have[k] == "" {
				t.Errorf("%s: missing %s", filepath.Base(f), k)
			}
		}
	}
}

// Every `pilot:` in apps/*/meta.md must name a panel that exists in the offers
// page and in each of its translations, or the button opens the wrong offer.
func TestPilotOffersExist(t *testing.T) {
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	b := &builder{root: root, files: fileCache{m: map[string]*string{}}}
	var offers []string
	for _, f := range glob(root+"/pages", ".html") {
		n := filepath.Base(f)
		if n == offersPage+".html" || strings.HasPrefix(n, offersPage+".") {
			offers = append(offers, n)
		}
	}
	if len(offers) == 0 {
		t.Fatal("no offers page")
	}
	for _, d := range glob(root+"/apps", "") {
		id := b.fm(d+"/meta.md", "pilot")
		if id == "" {
			continue
		}
		if !reOfferID.MatchString(id) {
			t.Errorf("%s: pilot: %q is not an offer id", filepath.Base(d), id)
			continue
		}
		for _, o := range offers {
			if !b.offerKnown(o, id) {
				t.Errorf("%s: pilot: %s has no panel in pages/%s", filepath.Base(d), id, o)
			}
		}
	}
}
