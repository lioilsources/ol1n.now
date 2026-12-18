package main

// Pilot call-out. An app whose meta.md carries `pilot: <offer id>` is looking
// for its first pilot customer: its page gets a badge and a button that leads
// to that offer on the offers page (pages/business.html), and its card on the
// index gets the badge.
//
// The offer id is the `data-skin` of the offer's panel. store.js opens the
// panel whose data-skin equals the URL hash, so the link is
// business.html#<id>; the panel's element id (`panel-<id>`) does not work as
// a hash. The generator knows no app by name: the front-matter is all there is.

import (
	"fmt"
	"regexp"
	"strings"
)

// offersPage is the standalone page that carries the offers.
const offersPage = "business"

var reOfferID = regexp.MustCompile(`^[a-z0-9-]+$`)

// offersFile: the offers page a visitor reading `lang` is sent to, and the
// language it is written in. A language the offers are not translated into
// gets English, not Czech; without an English page the base one is all there is.
func (b *builder) offersFile(lang string) (file, pageLang string) {
	if lang != base {
		for _, l := range []string{lang, "en"} {
			if isFile(b.root + "/pages/" + offersPage + "." + l + ".html") {
				return offersPage + "." + l + ".html", l
			}
		}
	}
	return offersPage + ".html", base
}

// offerKnown: does that page have a panel store.js can open for this hash?
func (b *builder) offerKnown(file, id string) bool {
	s, ok := b.files.read(b.root + "/pages/" + file)
	if !ok {
		return false
	}
	want := `data-skin="` + id + `"`
	for _, l := range awkLines(s) {
		if strings.Contains(l, `class="skin-panel"`) && strings.Contains(l, want) {
			return true
		}
	}
	return false
}

// pilot is the resolved call-out of one app page; the zero value means none.
type pilot struct {
	href     string // business.en.html#gastro
	hreflang string // set when the offers page is in another language than the app page
}

// pilotOf resolves the `pilot:` key of an app for a page in `lang`.
// An id that no panel carries would open the first offer instead of the right
// one, so it is dropped with a warning rather than linked.
func (b *builder) pilotOf(slug, id, lang string) pilot {
	if id == "" {
		return pilot{}
	}
	file, pageLang := b.offersFile(lang)
	if !reOfferID.MatchString(id) || !b.offerKnown(file, id) {
		warnOnce(b, "%s: pilot: %q is not an offer on pages/%s - no pilot call-out", slug, id, file)
		return pilot{}
	}
	p := pilot{href: file + "#" + id}
	if pageLang != lang {
		p.hreflang = pageLang
	}
	return p
}

func (p pilot) on() bool { return p.href != "" }

// pilotBadge goes next to the platform badges, in the language being built
// (on a foreign index a Czech card still gets that index's chrome).
func (b *builder) pilotBadge(p pilot) string {
	if !p.on() {
		return ""
	}
	return `<span class="badge pilot">` + esc(b.cat.t("badge.pilot")) + "</span>"
}

// pilotButton is the hero's call to action, on its own line under the badges.
func (b *builder) pilotButton(p pilot) string {
	if !p.on() {
		return ""
	}
	hl := ""
	if p.hreflang != "" {
		hl = ` hreflang="` + p.hreflang + `"`
	}
	return fmt.Sprintf("    <a class=\"dl-btn pilot-cta\" href=\"%s\"%s>%s</a>\n", p.href, hl, esc(b.cat.t("pilot.cta")))
}
