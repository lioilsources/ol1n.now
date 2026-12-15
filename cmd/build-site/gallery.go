package main

// The four gallery shapes (skins, visuals, fleets, decks). Each is gated on
// its manifest in dist/, copied there from apps/<slug>/<gallery>/, so nothing
// here knows an app by name.

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// tsvRows is `while IFS=$SEP read -r ...; done <<EOF $(tsv_rows file) EOF`.
func (b *builder) tsvRows(path string, n int) [][]string {
	s, _ := b.files.read(path)
	var out [][]string
	for _, l := range heredocLines(s) {
		out = append(out, bashRead(strings.ReplaceAll(l, "\t", sep), sep, n))
	}
	return out
}

// awkRows filters a TSV like `awk -F'\t' -v OFS=$SEP 'cond { $1 = $1; print }'`
// and reads the result back with `while IFS=$SEP read` into n variables.
func (b *builder) awkRows(path string, n int, keep func(f []string) bool) [][]string {
	s, _ := b.files.read(path)
	var rows []string
	for _, l := range awkLines(s) {
		f := awkFields(l)
		if keep(f) {
			rows = append(rows, strings.Join(f, sep))
		}
	}
	return readSepRows(rows, n)
}

func readSepRows(rows []string, n int) [][]string {
	// `printf '%s\n' "$_rows" | while read`: $(...) already stripped the
	// trailing newlines, which only matters for trailing empty rows
	joined := stripNL(strings.Join(rows, "\n"))
	if joined == "" && len(rows) == 0 {
		return nil
	}
	var out [][]string
	for _, l := range strings.Split(joined, "\n") {
		out = append(out, bashRead(l, sep, n))
	}
	return out
}

func shortName(s string) string {
	if i := strings.Index(s, " ("); i >= 0 {
		return s[:i]
	}
	return s
}

// mmss is $(( s / 60 )) / $(( s % 60 )) on the seconds column.
func mmss(s string) string {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		fatalf("not a whole number of seconds: %q", s)
	}
	return fmt.Sprintf("%d:%02d", v/60, v%60)
}

// ---- skins ----

func (b *builder) skinsHave(slug string) bool {
	return isFile(b.dist + "/skins/" + slug + "/skins.tsv")
}

func skinCardInner(slug, id, name, year string) string {
	return fmt.Sprintf(`<img src="skins/%s/%s/preview/preview.webp" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span><span class="y">%s</span>`,
		slug, id, esc(shortName(name)), esc(year))
}

func (b *builder) skinsTeaser(w *strings.Builder, slug string) {
	tsv := b.dist + "/skins/" + slug + "/skins" + b.gsfx + ".tsv"
	s, _ := b.files.read(tsv)
	n := strconv.Itoa(strings.Count(s, "\n"))
	c := b.cat
	fmt.Fprintf(w, "<section class=\"section\"><h2>%s</h2>\n", esc(c.t("skins.title")))
	fmt.Fprintf(w, "<p class=\"skins-intro\">%s</p>\n", esc(c.tf("skins.teaser_intro", n)))
	w.WriteString(`<div class="skin-picker">`)
	for _, r := range b.tsvRows(tsv, 11) {
		if r[0] == "" {
			continue
		}
		fmt.Fprintf(w, `<a class="skin-chip" href="%s#%s">`, b.pageName(slug, "skins", ""), r[0])
		w.WriteString(skinCardInner(slug, r[0], r[1], r[2]))
		w.WriteString("</a>")
	}
	w.WriteString("</div>\n")
	fmt.Fprintf(w, "<p class=\"skins-more\"><a href=\"%s\">%s</a></p>\n", b.pageName(slug, "skins", ""), esc(c.t("skins.more")))
	w.WriteString("</section>\n")
}

func (b *builder) skinAssetRows(slug, sk, cat string) [][]string {
	return b.awkRows(b.dist+"/skins/"+slug+"/assets"+b.gsfx+".tsv", 7, func(f []string) bool {
		return awkEq(field(f, 1), sk) && awkEq(field(f, 3), cat)
	})
}

func (b *builder) skinAssets(w *strings.Builder, slug, sk, cat, h, g string) {
	rows := b.skinAssetRows(slug, sk, cat)
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(w, `<div class="skin-cat"><h3>%s</h3><div class="sprite-grid %s">`, h, g)
	for _, r := range rows {
		cls := ""
		if strings.HasSuffix(r[3], "/roster.webp") {
			cls = " wide"
		}
		fmt.Fprintf(w, `<figure class="sprite%s"><img src="skins/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>`,
			cls, slug, r[0], r[3], esc(r[4]), r[5], r[6], esc(r[4]))
	}
	w.WriteString("</div></div>\n")
}

// audioPlayer: the play button flips to "pause" in store.js, so its two
// labels ride along on the element
func (b *builder) audioPlayer(w *strings.Builder) {
	c := b.cat
	w.WriteString(`<div class="audio" data-audio="music">`)
	fmt.Fprintf(w, `<div class="player" hidden data-play="%s" data-pause="%s">`, esc(c.t("player.play")), esc(c.t("player.pause")))
	fmt.Fprintf(w, `<button type="button" class="p-prev" aria-label="%s">⏮</button>`, esc(c.t("player.prev")))
	fmt.Fprintf(w, `<button type="button" class="p-play" aria-label="%s">▶</button>`, esc(c.t("player.play")))
	fmt.Fprintf(w, `<button type="button" class="p-next" aria-label="%s">⏭</button>`, esc(c.t("player.next")))
	w.WriteString(`<span class="p-title"></span><progress class="p-bar" max="100" value="0"></progress></div>`)
	w.WriteString(`<ol class="tracklist">`)
}

func (b *builder) skinAudio(w *strings.Builder, slug, sk, cat, h string) {
	rows := b.skinAssetRows(slug, sk, cat)
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(w, `<div class="skin-cat"><h3>%s</h3>`, h)
	if cat == "sfx" {
		w.WriteString(`<div class="sfx-grid" data-audio="sfx">`)
		for _, r := range rows {
			fmt.Fprintf(w, `<a class="sfx-btn" href="skins/%s/%s/%s" data-src="skins/%s/%s/%s"><span class="i">▶</span>%s</a>`,
				slug, r[0], r[3], slug, r[0], r[3], esc(r[4]))
		}
		w.WriteString("</div>")
	} else {
		b.audioPlayer(w)
		for _, r := range rows {
			fmt.Fprintf(w, `<li><a href="skins/%s/%s/%s" data-src="skins/%s/%s/%s">%s <span class="d">%s</span></a></li>`,
				slug, r[0], r[3], slug, r[0], r[3], esc(r[4]), mmss(r[5]))
		}
		w.WriteString("</ol></div>")
	}
	w.WriteString("</div>\n")
}

func pluralShip(n string) string {
	switch n {
	case "1":
		return "loď"
	case "2", "3", "4":
		return "lodě"
	}
	return "lodí"
}

func (b *builder) vesselsLabel(n string) string {
	if b.cat.lang == "cs" {
		return n + " " + pluralShip(n)
	}
	return b.cat.tf("skins.vessels", n)
}

func (b *builder) skinsPage(w *strings.Builder, slug, appname string) {
	c := b.cat
	tsv := b.dist + "/skins/" + slug + "/skins" + b.gsfx + ".tsv"
	s, _ := b.files.read(tsv)
	n := strconv.Itoa(strings.Count(s, "\n"))
	rows := b.tsvRows(tsv, 11)
	w.WriteString("<section class=\"skins\" id=\"skins\">\n")
	fmt.Fprintf(w, "<h1>%s</h1>\n", esc(c.t("skins.title")))
	fmt.Fprintf(w, "<p class=\"skins-intro\">%s</p>\n", esc(c.tf("skins.page_intro", n, appname)))
	fmt.Fprintf(w, `<div class="skin-picker" role="tablist" aria-label="%s">`, esc(c.t("skins.title")))
	for _, r := range rows {
		if r[0] == "" {
			continue
		}
		fmt.Fprintf(w, `<button type="button" class="skin-chip" role="tab" data-skin="%s" id="tab-%s" aria-selected="false" aria-controls="panel-%s">`, r[0], r[0], r[0])
		w.WriteString(skinCardInner(slug, r[0], r[1], r[2]))
		w.WriteString("</button>")
	}
	w.WriteString("</div>\n")
	for _, r := range rows {
		id, name, theme, vessels, bloom, crt, tint, notes, wiki, px := r[0], r[1], r[3], r[4], r[5], r[6], r[7], r[8], r[9], r[10]
		if id == "" {
			continue
		}
		fmt.Fprintf(w, "<div class=\"skin-panel\" id=\"panel-%s\" role=\"tabpanel\" aria-labelledby=\"tab-%s\" data-skin=\"%s\" data-pixelart=\"%s\">\n", id, id, id, px)
		fmt.Fprintf(w, `<header class="skin-head"><h2>%s</h2>`, esc(name))
		fmt.Fprintf(w, `<p class="skin-theme">%s`, esc(theme))
		if vessels != "" && vessels != "0" {
			fmt.Fprintf(w, " · %s", esc(b.vesselsLabel(vessels)))
		}
		w.WriteString(`</p><div class="badges">`)
		if bloom != "" && bloom != "—" {
			fmt.Fprintf(w, `<span class="badge">%s</span>`, esc(c.tf("skins.bloom", bloom)))
		}
		if crt != "" && crt != "—" {
			fmt.Fprintf(w, `<span class="badge">%s</span>`, esc(c.tf("skins.crt", crt)))
		}
		if tint != "" && tint != "—" {
			fmt.Fprintf(w, `<span class="badge">%s</span>`, esc(c.tf("skins.tint", tint)))
		}
		if px == "1" {
			fmt.Fprintf(w, `<span class="badge">%s</span>`, esc(c.t("skins.pixelart")))
		}
		w.WriteString("</div>")
		if notes != "" || wiki != "" {
			fmt.Fprintf(w, `<p class="skin-notes">%s`, esc(notes))
			if notes != "" && wiki != "" {
				w.WriteString(" · ")
			}
			if wiki != "" {
				fmt.Fprintf(w, `<a href="%s" rel="noopener">%s</a>`, esc(wiki), esc(c.t("skins.wiki")))
			}
			w.WriteString("</p>")
		}
		w.WriteString("</header>\n")
		b.skinAssets(w, slug, id, "preview", c.t("cat.preview"), "hero")
		b.skinAssets(w, slug, id, "vessels", c.t("cat.vessels"), "")
		b.skinAssets(w, slug, id, "enemies", c.t("cat.enemies"), "")
		b.skinAssets(w, slug, id, "boss", c.t("cat.boss"), "")
		b.skinAssets(w, slug, id, "asteroids", c.t("cat.asteroids"), "")
		b.skinAssets(w, slug, id, "fx", c.t("cat.fx"), "")
		b.skinAssets(w, slug, id, "ui", c.t("cat.ui"), "ui")
		b.skinAssets(w, slug, id, "backgrounds", c.t("cat.backgrounds"), "bg")
		b.skinAudio(w, slug, id, "sfx", c.t("cat.sfx"))
		b.skinAudio(w, slug, id, "music", c.t("cat.music"))
		w.WriteString("</div>\n")
	}
	fmt.Fprintf(w, "<p class=\"skins-disclaimer\">%s</p>\n", esc(c.tf("skins.disclaimer", appname)))
	w.WriteString("</section>\n")
}

// i18nGallery writes dist/skins/<slug>/{skins,assets}.<lang>.tsv, the
// manifests the skin functions read for that language. Rows are keyed on the
// source string (`label.<text>`); a cell with no row passes through.
func (b *builder) i18nGallery(slug, lang, catPath string) {
	dir := b.dist + "/skins/" + slug
	for _, which := range []string{"skins", "assets"} {
		src := dir + "/" + which + ".tsv"
		dst := dir + "/" + which + "." + lang + ".tsv"
		data, ok := b.files.read(src)
		if !ok {
			continue
		}
		b.files.forget(dst)
		catData, ok := b.files.read(catPath)
		if !ok {
			writeFile(dst, data)
			continue
		}
		m := map[string]string{}
		for _, l := range awkLines(catData) {
			f := awkFields(l)
			if len(f) >= 2 && strings.HasPrefix(f[0], "label.") {
				m[f[0][6:]] = f[1]
			}
		}
		tr := func(f []string, i int) []string {
			for len(f) < i {
				f = append(f, "")
			}
			if v, ok := m[f[i-1]]; ok {
				f[i-1] = v
			}
			return f
		}
		var out strings.Builder
		for _, l := range awkLines(data) {
			f := awkFields(l)
			if which == "skins" {
				for _, i := range []int{4, 6, 7, 8, 9} {
					f = tr(f, i)
				}
			} else {
				f = tr(f, 5)
			}
			out.WriteString(strings.Join(f, "\t") + "\n")
		}
		writeFile(dst, out.String())
	}
}

// ---- visuals ----

func (b *builder) visualsHave(slug string) bool {
	return isFile(b.dist + "/visuals/" + slug + "/cats.tsv")
}

func (b *builder) visualsRows(slug, cat string) [][]string {
	s, _ := b.files.read(b.dist + "/visuals/" + slug + "/assets.tsv")
	var rows []string
	for _, l := range awkLines(s) {
		f := awkFields(l)
		if awkEq(field(f, 1), cat) {
			rows = append(rows, strings.Join(f, sep))
		}
	}
	sortNumKey(rows, sep, 2)
	// heredoc of $(visuals_rows): always at least one (possibly empty) line
	var out [][]string
	for _, l := range heredocLines(strings.Join(rows, "\n")) {
		out = append(out, bashRead(l, sep, 6))
	}
	return out
}

func visualsPx(kind string) string {
	if kind == "pixel" {
		return "1"
	}
	return "0"
}

func visualsGrid(kind string) string {
	if kind == "pixel" {
		return ""
	}
	return kind
}

func (b *builder) visualsGridHTML(w *strings.Builder, slug, cat, grid string) {
	fmt.Fprintf(w, `<div class="sprite-grid %s">`, grid)
	wide := ""
	if grid == "wide" {
		wide = " wide"
	}
	for _, r := range b.visualsRows(slug, cat) {
		if r[2] == "" {
			continue
		}
		fmt.Fprintf(w, `<figure class="sprite%s"><img src="visuals/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>`,
			wide, slug, cat, r[2], esc(r[3]), r[4], r[5], esc(r[3]))
	}
	w.WriteString("</div>")
}

func (b *builder) visualsTeaser(w *strings.Builder, slug, meta, bmeta string) {
	c := b.cat
	assets, _ := b.files.read(b.dist + "/visuals/" + slug + "/assets.tsv")
	total := strconv.Itoa(grepCountNonEmpty(assets))
	cats, _ := b.files.read(b.dist + "/visuals/" + slug + "/cats.tsv")
	first := ""
	if l := awkLines(cats); len(l) > 0 {
		first = l[0]
	}
	cat := cutF(first, 1, false)
	kind := cutF(first, 4, false)
	grid := visualsGrid(kind)
	max := 8
	switch kind {
	case "sheet", "wide":
		max = 1
	case "hero", "portrait":
		max = 6
	}
	intro := b.fm(meta, "visuals")
	ilang := ""
	if intro == "" {
		intro = b.fm(bmeta, "visuals")
		if c.lang != base {
			ilang = ` lang="` + base + `" dir="ltr"`
		}
	}
	intro = strings.ReplaceAll(intro, "{n}", total)
	fmt.Fprintf(w, "<section class=\"section\"><h2>%s</h2>\n", esc(c.t("visuals.title")))
	if intro != "" {
		fmt.Fprintf(w, "<p class=\"skins-intro\"%s>%s</p>\n", ilang, esc(intro))
	}
	gridCls := ""
	if grid != "" {
		gridCls = " " + grid
	}
	fmt.Fprintf(w, `<div class="visuals-cat" data-pixelart="%s"><div class="sprite-grid%s">`, visualsPx(kind), gridCls)
	n := 0
	for _, r := range b.visualsRows(slug, cat) {
		if r[2] == "" {
			continue
		}
		n++
		if n > max {
			continue
		}
		fmt.Fprintf(w, `<figure class="sprite"><img src="visuals/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>`,
			slug, cat, r[2], esc(r[3]), r[4], r[5], esc(r[3]))
	}
	w.WriteString("</div></div>\n")
	fmt.Fprintf(w, "<p class=\"skins-more\"><a href=\"%s-visuals.html\">%s</a></p>\n", slug, esc(c.t("visuals.more")))
	w.WriteString("</section>\n")
}

func (b *builder) visualsPage(w *strings.Builder, slug, appname string) {
	w.WriteString("<section class=\"skins\" id=\"visuals\">\n")
	fmt.Fprintf(w, "<h1 class=\"skin-head\">%s — vizuály</h1>\n", esc(appname))
	for _, r := range b.tsvRows(b.dist+"/visuals/"+slug+"/cats.tsv", 4) {
		id, title, note, kind := r[0], r[1], r[2], r[3]
		if id == "" {
			continue
		}
		fmt.Fprintf(w, `<div class="skin-cat visuals-cat" data-pixelart="%s" id="%s">`, visualsPx(kind), id)
		fmt.Fprintf(w, "<h3>%s</h3>", esc(title))
		if note != "" {
			fmt.Fprintf(w, `<p class="skin-notes">%s</p>`, esc(note))
		}
		b.visualsGridHTML(w, slug, id, visualsGrid(kind))
		w.WriteString("</div>\n")
	}
	w.WriteString("</section>\n")
}

// ---- fleets ----

func (b *builder) fleetsHave(slug string) bool {
	return isFile(b.dist + "/fleets/" + slug + "/fleets.tsv")
}

var unitIDs = []string{"pawn", "knight", "bishop", "rook", "queen", "king"}

func unitLabel(u string) string {
	switch u {
	case "pawn":
		return "Pěšec"
	case "knight":
		return "Jezdec"
	case "bishop":
		return "Střelec"
	case "rook":
		return "Věž"
	case "queen":
		return "Dáma"
	case "king":
		return "Král"
	}
	return u
}

func unitElement(u string) string {
	switch u {
	case "pawn":
		return "kinetický"
	case "knight":
		return "vodní"
	case "bishop":
		return "ohnivý"
	case "rook":
		return "ledový"
	case "queen", "king":
		return "elektrický"
	}
	return ""
}

// secs: 400 -> "0,40" (Czech decimal comma)
func secs(ms string) string {
	return strings.ReplaceAll(fmt.Sprintf("%.2f", awkNum(ms)/1000), ".", ",")
}

func pluralWin(n string) string {
	switch n {
	case "1":
		return "výhra"
	case "2", "3", "4":
		return "výhry"
	}
	return "výher"
}

func unlockLabel(u string) string {
	switch {
	case u == "starter":
		return "od začátku"
	case strings.HasPrefix(u, "wins:"):
		n := u[5:]
		return n + " " + pluralWin(n)
	case strings.HasPrefix(u, "pack:"):
		return "balíček " + strings.ToUpper(u[5:])
	}
	return u
}

// gestureSVG: the 3x3 lock-screen pattern that starts a maneuver.
func gestureSVG(dots string) string {
	var d []float64
	if dots != "" {
		for _, p := range strings.Split(dots, "-") {
			d = append(d, awkNum(p))
		}
	}
	px := func(v float64) float64 { return 0.2 + 0.3*math.Mod(v, 3) }
	py := func(v float64) float64 { return 0.2 + 0.3*math.Trunc(v/3) }
	var w strings.Builder
	w.WriteString(`<svg class="gesture" viewBox="0 0 1 1" aria-hidden="true">`)
	for i := 0; i < 9; i++ {
		fmt.Fprintf(&w, `<circle class="d" cx="%.2f" cy="%.2f" r="0.035"/>`, 0.2+0.3*float64(i%3), 0.2+0.3*float64(i/3))
	}
	w.WriteString(`<polyline class="g" points="`)
	for i, v := range d {
		s := ""
		if i > 0 {
			s = " "
		}
		fmt.Fprintf(&w, "%s%.2f,%.2f", s, px(v), py(v))
	}
	w.WriteString(`"/>`)
	for i, v := range d {
		cls, r := "v", "0.055"
		if i == len(d)-1 {
			cls, r = "h", "0.075"
		}
		fmt.Fprintf(&w, `<circle class="%s" cx="%.2f" cy="%.2f" r="%s"/>`, cls, px(v), py(v), r)
	}
	w.WriteString("</svg>")
	return w.String()
}

// boardSVG: an 8x8 board from pages/boards.tsv. Row 0 is white's back rank
// and white sits at the bottom, hence y = 7 - row.
func (b *builder) boardSVG(boards, id string) string {
	glyph := map[string]string{"pawn": "♟", "knight": "♞", "bishop": "♝", "rook": "♜", "queen": "♛", "king": "♚"}
	var w strings.Builder
	w.WriteString(`<svg class="board" viewBox="0 0 8 8" role="img" aria-label="Šachovnice 8×8">`)
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			cls := "sq"
			if (r+c)%2 != 0 {
				cls = "sq d"
			}
			fmt.Fprintf(&w, `<rect class="%s" x="%d" y="%d" width="1" height="1"/>`, cls, c, r)
		}
	}
	s, _ := b.files.read(boards)
	type mark struct{ row, col, mark, piece, color string }
	var ms []mark
	for _, l := range awkLines(s) {
		f := awkFields(l)
		if awkEq(field(f, 1), id) {
			ms = append(ms, mark{field(f, 2), field(f, 3), field(f, 4), field(f, 5), field(f, 6)})
		}
	}
	for _, m := range ms {
		x, y := awkNum(m.col), 7-awkNum(m.row)
		switch m.mark {
		case "field":
			fmt.Fprintf(&w, `<rect class="pf" x="%.2f" y="%.2f" width="0.76" height="0.76" rx="0.16"/>`, x+0.12, y+0.12)
		case "move":
			fmt.Fprintf(&w, `<circle class="mv" cx="%.1f" cy="%.1f" r="0.17"/>`, x+0.5, y+0.5)
		case "jump":
			fmt.Fprintf(&w, `<circle class="mv" cx="%.1f" cy="%.1f" r="0.17"/><circle class="jp" cx="%.1f" cy="%.1f" r="0.34"/>`, x+0.5, y+0.5, x+0.5, y+0.5)
		case "capture":
			fmt.Fprintf(&w, `<rect class="cap" x="%.2f" y="%.2f" width="0.88" height="0.88" rx="0.14"/>`, x+0.06, y+0.06)
		}
	}
	for _, m := range ms {
		if m.mark != "self" && m.mark != "ally" && m.mark != "enemy" {
			continue
		}
		self := ""
		if m.mark == "self" {
			self = " self"
		}
		fmt.Fprintf(&w, `<text class="pc %s%s" x="%.1f" y="%.2f">%s&#xFE0E;</text>`, m.color, self, awkNum(m.col)+0.5, 7-awkNum(m.row)+0.79, glyph[m.piece])
	}
	w.WriteString("</svg>")
	return w.String()
}

func (b *builder) fleetShips(w *strings.Builder, slug, fl, cat, h string) {
	rows := b.awkRows(b.dist+"/fleets/"+slug+"/assets.tsv", 7, func(f []string) bool {
		return awkEq(field(f, 1), fl) && awkEq(field(f, 3), cat)
	})
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(w, `<div class="skin-cat"><h3>%s</h3><div class="sprite-grid">`, h)
	for _, r := range rows {
		fmt.Fprintf(w, `<figure class="sprite"><img src="fleets/%s/%s/%s" alt="%s" width="%s" height="%s" loading="lazy" decoding="async"><figcaption>%s</figcaption></figure>`,
			slug, r[0], r[3], esc(r[4]), r[5], r[6], esc(r[4]))
	}
	w.WriteString("</div></div>\n")
}

func (b *builder) fleetAudio(w *strings.Builder, slug, cat, h, note string) {
	rows := b.awkRows(b.dist+"/fleets/"+slug+"/common.tsv", 6, func(f []string) bool {
		return awkEq(field(f, 1), cat)
	})
	if len(rows) == 0 {
		return
	}
	fmt.Fprintf(w, `<div class="skin-cat"><h3>%s</h3>`, h)
	if note != "" {
		fmt.Fprintf(w, `<p class="skin-notes">%s</p>`, esc(note))
	}
	if cat == "sfx" {
		w.WriteString(`<div class="sfx-grid" data-audio="sfx">`)
		for _, r := range rows {
			fmt.Fprintf(w, `<a class="sfx-btn" href="fleets/%s/common/%s" data-src="fleets/%s/common/%s"><span class="i">▶</span>%s</a>`,
				slug, r[2], slug, r[2], esc(r[3]))
		}
		w.WriteString("</div>")
	} else {
		b.audioPlayer(w)
		for _, r := range rows {
			fmt.Fprintf(w, `<li><a href="fleets/%s/common/%s" data-src="fleets/%s/common/%s">%s <span class="d">%s</span></a></li>`,
				slug, r[2], slug, r[2], esc(r[3]), mmss(r[4]))
		}
		w.WriteString("</ol></div>")
	}
	w.WriteString("</div>\n")
}

func (b *builder) fleetManeuvers(w *strings.Builder, slug, u string) {
	rows := b.awkRows(b.dist+"/fleets/"+slug+"/maneuvers.tsv", 14, func(f []string) bool {
		return awkEq(field(f, 2), u)
	})
	if len(rows) == 0 {
		return
	}
	w.WriteString(`<div class="man-grid">`)
	for _, r := range rows {
		id, ship, name, desc, energy, dur, pat, unlock, price, unt, tags, shots := r[0], r[1], r[4], r[5], r[6], r[7], r[8], r[9], r[10], r[11], r[12], r[13]
		fmt.Fprintf(w, `<article class="man-card" data-man="%s" data-unit="%s">`, esc(id), ship)
		fmt.Fprintf(w, `<div class="man-anim"><canvas class="man-canvas" width="340" height="340" role="img" aria-label="Dráha manévru %s"></canvas></div>`, esc(name))
		w.WriteString(`<div class="man-body"><div class="man-head">`)
		w.WriteString(gestureSVG(pat))
		fmt.Fprintf(w, `<div><h4>%s</h4><p class="man-unlock">%s</p></div></div>`, esc(name), unlockLabel(unlock))
		fmt.Fprintf(w, `<p class="man-desc">%s</p>`, esc(desc))
		w.WriteString(`<ul class="man-stats">`)
		fmt.Fprintf(w, `<li title="Energie">⚡ %s</li>`, energy)
		fmt.Fprintf(w, `<li title="Trvání">%s s</li>`, secs(dur))
		if shots != "0" {
			fmt.Fprintf(w, `<li title="Výstřely">%s ×</li>`, shots)
		}
		if unt != "" {
			w.WriteString(`<li class="hl" title="Střely procházejí skrz">nezasažitelný</li>`)
		}
		if strings.Contains(tags, "shield") {
			w.WriteString(`<li class="hl" title="Zvedá štít">štít</li>`)
		}
		if strings.Contains(tags, "control") {
			w.WriteString(`<li title="Řízení zůstává na pilotovi">volné řízení</li>`)
		}
		if strings.Contains(tags, "mirror") {
			w.WriteString(`<li title="Zrcadlené gesto letí zrcadlený manévr">zrcadlitelný</li>`)
		}
		if price != "" {
			fmt.Fprintf(w, `<li title="Cena v kreditech">%s kr.</li>`, price)
		}
		w.WriteString("</ul></div></article>")
	}
	w.WriteString("</div>\n")
}

func (b *builder) fleetsTeaser(w *strings.Builder, slug string) {
	c := b.cat
	fl, _ := b.files.read(b.dist + "/fleets/" + slug + "/fleets.tsv")
	n := strconv.Itoa(grepCountNonEmpty(fl))
	m := "0"
	if s, ok := b.files.read(b.dist + "/fleets/" + slug + "/maneuvers.tsv"); ok {
		m = strconv.Itoa(grepCountNonEmpty(s))
	}
	fmt.Fprintf(w, "<section class=\"section\"><h2>%s</h2>\n", esc(c.t("fleets.title")))
	if m != "0" {
		fmt.Fprintf(w, "<p class=\"skins-intro\">%s</p>\n", esc(c.tf("fleets.teaser_intro_man", n, m)))
	} else {
		fmt.Fprintf(w, "<p class=\"skins-intro\">%s</p>\n", esc(c.tf("fleets.teaser_intro", n)))
	}
	w.WriteString(`<div class="skin-picker">`)
	for _, r := range b.tsvRows(b.dist+"/fleets/"+slug+"/fleets.tsv", 5) {
		if r[0] == "" {
			continue
		}
		fmt.Fprintf(w, `<a class="skin-chip" href="%s-fleets.html#%s"><img src="fleets/%s/%s/preview/preview.webp" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span></a>`,
			slug, r[0], slug, r[0], esc(r[1]))
	}
	w.WriteString("</div>\n")
	fmt.Fprintf(w, "<p class=\"skins-more\"><a href=\"%s-fleets.html\">%s</a></p>\n", slug, esc(c.t("fleets.more")))
	w.WriteString("</section>\n")
}

func (b *builder) fleetsPage(w *strings.Builder, slug, appname string) {
	fl, _ := b.files.read(b.dist + "/fleets/" + slug + "/fleets.tsv")
	n := strconv.Itoa(grepCountNonEmpty(fl))
	rows := b.tsvRows(b.dist+"/fleets/"+slug+"/fleets.tsv", 5)
	fmt.Fprintf(w, "<section class=\"skins fleets\" id=\"fleets\" data-slug=\"%s\">\n", slug)
	w.WriteString("<h1>Flotily</h1>\n")
	fmt.Fprintf(w, "<p class=\"skins-intro\">%s flotil pro %s. Každá překresluje všech šest typů lodí v bílé i černé variantě — flotila je čistě vizuální, pohyb figur ani souboj se s ní nemění.</p>\n", n, esc(appname))
	w.WriteString(`<div class="skin-picker" role="tablist" aria-label="Flotily">`)
	for _, r := range rows {
		if r[0] == "" {
			continue
		}
		fmt.Fprintf(w, `<button type="button" class="skin-chip" role="tab" data-skin="%s" id="tab-%s" aria-selected="false" aria-controls="panel-%s">`, r[0], r[0], r[0])
		fmt.Fprintf(w, `<img src="fleets/%s/%s/preview/preview.webp" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span>`, slug, r[0], esc(r[1]))
		if r[4] == "1" {
			w.WriteString(`<span class="y">výchozí</span>`)
		}
		w.WriteString("</button>")
	}
	w.WriteString("</div>\n")
	for _, r := range rows {
		if r[0] == "" {
			continue
		}
		fmt.Fprintf(w, "<div class=\"skin-panel\" id=\"panel-%s\" role=\"tabpanel\" aria-labelledby=\"tab-%s\" data-skin=\"%s\">\n", r[0], r[0], r[0])
		fmt.Fprintf(w, `<header class="skin-head"><h2>%s</h2><p class="skin-theme">%s</p>`, esc(r[1]), esc(r[2]))
		if r[3] != "" {
			fmt.Fprintf(w, `<p class="skin-notes">%s</p>`, esc(r[3]))
		}
		w.WriteString("</header>\n")
		b.fleetShips(w, slug, r[0], "white", "Bílá flotila")
		b.fleetShips(w, slug, r[0], "black", "Černá flotila")
		w.WriteString("</div>\n")
	}
	if mans, ok := b.files.read(b.dist + "/fleets/" + slug + "/maneuvers.tsv"); ok {
		w.WriteString("<section class=\"maneuvers\" id=\"manevry\">\n")
		w.WriteString("<h2>Manévry</h2>\n")
		fmt.Fprintf(w, "<p class=\"skins-intro\">%d manévrů: dvanáct rodin, které umí každá loď po svém, plus jeden vlastní. Spouští se gestem nakresleným do mřížky 3×3 — jako odemykání Androidu — a stojí energii, která se sama dobíjí. Dráhy níž jsou vzorkované přímo z herního katalogu, takže loď na plátně letí to, co letí v souboji.</p>\n", grepCountNonEmpty(mans))
		w.WriteString(`<div class="unit-picker" role="tablist" aria-label="Typy lodí">`)
		for _, u := range unitIDs {
			fmt.Fprintf(w, `<button type="button" class="unit-chip" role="tab" data-unit="%s" aria-selected="false">`, u)
			fmt.Fprintf(w, `<img data-unit-img="%s" src="fleets/%s/vanguard/white/%s.webp" alt="" width="256" height="256" loading="lazy" decoding="async">`, u, slug, u)
			fmt.Fprintf(w, `<span class="n">%s</span><span class="y">%s</span></button>`, unitLabel(u), unitElement(u))
		}
		w.WriteString("</div>\n")
		for _, u := range unitIDs {
			fmt.Fprintf(w, `<div class="unit-panel" data-unit="%s">`, u)
			b.fleetManeuvers(w, slug, u)
			w.WriteString("</div>\n")
		}
		w.WriteString("</section>\n")
	}
	w.WriteString("<section class=\"fleet-audio\">\n<h2>Zvuk souboje</h2>\n")
	b.fleetAudio(w, slug, "sfx", "Zvuky (SFX)",
		"Zvuk výstřelu i exploze určuje element lodi, ne flotila: pěšec střílí kineticky, jezdec vodou, střelec ohněm, věž ledem, dáma a král elektřinou.")
	b.fleetAudio(w, slug, "music", "Hudba", "Souboji hraje téma útočící lodi.")
	w.WriteString("</section>\n")
	w.WriteString("</section>\n")
}

// ---- decks ----

func (b *builder) decksHave(slug string) bool {
	return isFile(b.dist + "/decks/" + slug + "/decks.tsv")
}

func pluralCard(n string) string {
	switch n {
	case "1":
		return "kartička"
	case "2", "3", "4":
		return "kartičky"
	}
	return "kartiček"
}

func (b *builder) cardsLabel(n string) string {
	if b.cat.lang == "cs" {
		return n + " " + pluralCard(n)
	}
	return b.cat.tf("decks.cards", n)
}

func hq(v string) string { return attr(v) } // awk h(): & < > "

func (b *builder) decks(w *strings.Builder, slug string) {
	c := b.cat
	dir := b.dist + "/decks/" + slug
	dk, _ := b.files.read(dir + "/decks.tsv")
	n := strconv.Itoa(grepCountNonEmpty(dk))
	deckRows := b.tsvRows(dir+"/decks.tsv", 5)
	fmt.Fprintf(w, "<section class=\"section skins decks\" id=\"decks\"><h2>%s</h2>\n", esc(c.t("decks.title")))
	fmt.Fprintf(w, "<p class=\"skins-intro\">%s</p>\n", esc(c.tf("decks.intro", n)))
	fmt.Fprintf(w, `<div class="skin-picker" role="tablist" aria-label="%s">`, esc(c.t("decks.title")))
	for _, r := range deckRows {
		id, title, count, free, cover := r[0], r[1], r[2], r[3], r[4]
		if id == "" {
			continue
		}
		fmt.Fprintf(w, `<button type="button" class="skin-chip" role="tab" data-skin="%s" id="tab-%s" aria-selected="false" aria-controls="panel-%s">`, id, id, id)
		y := ""
		if free == "1" {
			y = c.t("decks.free")
		} else {
			y = b.cardsLabel(count)
		}
		fmt.Fprintf(w, `<img src="decks/%s/%s/%s" alt="" width="384" height="384" loading="lazy" decoding="async"><span class="n">%s</span><span class="y">%s</span>`,
			slug, id, cover, esc(c.tOr("deck."+id, title)), esc(y))
		w.WriteString("</button>")
	}
	w.WriteString("</div>\n")

	// translation switch: words.tsv's header names the languages; English
	// leads, the page's own language is the bold word and is not offered
	var sw []string
	col := map[string]int{}
	wrow := map[string]string{}
	if wf, ok := b.files.read(dir + "/words.tsv"); ok {
		lines := awkLines(wf)
		head := ""
		if len(lines) > 0 {
			head = lines[0]
		}
		cand := append([]string{"en"}, words(strings.ReplaceAll(cutF(head, 3, true), "\t", " "))...)
		for _, l := range cand {
			skip := l == c.lang
			for _, x := range sw {
				if x == l {
					skip = true
				}
			}
			if !skip {
				sw = append(sw, l)
			}
		}
		fmt.Fprintf(w, `<div class="tr-pick" role="group" aria-label="%s" hidden><span class="tr-label">%s</span>`, esc(c.t("decks.tr")), esc(c.t("decks.tr"))+":")
		for i, l := range sw {
			pressed := "false"
			if i == 0 {
				pressed = "true"
			}
			fmt.Fprintf(w, `<button type="button" data-tr="%s" lang="%s" aria-pressed="%s"><img src="assets/img/flag-%s.svg" alt="" width="18" height="12">%s</button>`,
				l, l, pressed, l, esc(langName(l)))
		}
		w.WriteString("</div>\n")
		for i, l := range lines {
			f := awkFields(l)
			if i == 0 {
				for j := 3; j <= len(f); j++ {
					col[f[j-1]] = j
				}
				continue
			}
			wrow[field(f, 1)+"\x1c"+field(f, 2)] = l
		}
	}
	word := func(l, row, label string) string {
		if j, ok := col[l]; ok && row != "" {
			f := strings.Split(row, "\t")
			if v := field(f, j); v != "" {
				return v
			}
		}
		if l == "cs" {
			return label
		}
		return ""
	}
	cards, _ := b.files.read(dir + "/cards.tsv")
	styles := b.tsvRows(dir+"/styles.tsv", 5)

	for _, r := range deckRows {
		id, title, count, free := r[0], r[1], r[2], r[3]
		if id == "" {
			continue
		}
		fmt.Fprintf(w, "<div class=\"skin-panel\" id=\"panel-%s\" role=\"tabpanel\" aria-labelledby=\"tab-%s\" data-skin=\"%s\">\n", id, id, id)
		fmt.Fprintf(w, `<header class="skin-head"><h3>%s</h3><div class="badges">`, esc(c.tOr("deck."+id, title)))
		fmt.Fprintf(w, `<span class="badge">%s</span>`, esc(b.cardsLabel(count)))
		if free == "1" {
			fmt.Fprintf(w, `<span class="badge featured">%s</span>`, esc(c.t("decks.free_badge")))
		}
		w.WriteString("</div></header>\n")
		for _, st := range styles {
			sdeck, sid, slabel, sdesc := st[0], st[2], st[3], st[4]
			if sdeck != id {
				continue
			}
			sdesc = c.tOr("style."+sid+".desc", sdesc)
			fmt.Fprintf(w, `<div class="skin-cat"><h4>%s</h4>`, esc(c.tOr("style."+sid, slabel)))
			if sdesc != "" {
				fmt.Fprintf(w, `<p class="skin-notes">%s</p>`, esc(sdesc))
			}
			w.WriteString(`<div class="sprite-grid cards">`)
			var out []string
			for _, l := range awkLines(cards) {
				f := awkFields(l)
				if !(awkEq(field(f, 1), id) && awkEq(field(f, 2), sid)) {
					continue
				}
				k := strings.TrimSuffix(field(f, 4), ".webp")
				row := wrow[id+"\x1c"+k]
				m := hq(word(c.lang, row, field(f, 5)))
				s := fmt.Sprintf(`<figure class="sprite"><img src="decks/%s/%s/%s/%s" alt="%s" width="384" height="384" loading="lazy" decoding="async"><figcaption><b>%s</b>`, slug, id, sid, field(f, 4), m, m)
				for i, l := range sw {
					t := word(l, row, field(f, 5))
					if t != "" {
						hidden := " hidden"
						if i == 0 {
							hidden = ""
						}
						s += fmt.Sprintf(`<span lang="%s"%s>%s</span>`, l, hidden, hq(t))
					}
				}
				out = append(out, field(f, 3)+"\t"+s+"</figcaption></figure>")
			}
			sortNumKey(out, "\t", 1)
			for _, l := range out {
				w.WriteString(cutF(l, 2, true))
			}
			w.WriteString("</div></div>\n")
		}
		w.WriteString("</div>\n")
	}
	w.WriteString("</section>\n")
}

func writeFile(path, data string) {
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		fatalf("%v", err)
	}
}
