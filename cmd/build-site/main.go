// Command build-site generates the static store site from apps/*/meta.md
// into dist/. It replaced scripts/build-site.sh (bash + sed/awk, ~1 h on CI)
// and reproduces its output byte for byte; the comments of the bash version
// explain most of the edge cases kept here.
//
// Usage: go run ./cmd/build-site [repo root]   (default: current directory)
package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type builder struct {
	root, dist, apps, tpl, site string
	cssver, jsver               string
	files                       fileCache
	cat                         *catalog // the language being built
	gsfx                        string   // suffix of the gallery manifests of that language
	headTpl, footTpl            []string
	pages                       map[string]string // dist/*.html, written at the end
	warnings                    int
	warned                      map[string]bool // messages already printed (an app is built once per language)
}

func fatalf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "build-site: "+format+"\n", a...)
	os.Exit(1)
}

func warnf(b *builder, format string, a ...any) {
	b.warnings++
	fmt.Fprintf(os.Stderr, "  warning: "+format+"\n", a...)
}

// warnOnce is warnf for a finding that every language of an app would repeat.
func warnOnce(b *builder, format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	if b.warned[msg] {
		return
	}
	if b.warned == nil {
		b.warned = map[string]bool{}
	}
	b.warned[msg] = true
	warnf(b, "%s", msg)
}

func main() {
	start := time.Now()
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	root, err := filepath.Abs(root)
	if err != nil {
		fatalf("%v", err)
	}
	b := &builder{
		root:  root,
		dist:  root + "/dist",
		apps:  root + "/apps",
		tpl:   root + "/templates",
		files: fileCache{m: map[string]*string{}},
		pages: map[string]string{},
	}
	b.build()
	fmt.Printf("Done -> %s (%d pages, %.1fs)\n", b.dist, len(b.pages), time.Since(start).Seconds())
}

// hashf: first 8 hex digits of the file's md5, for cache-busting.
func hashf(path string) string {
	f, err := os.Open(path)
	if err != nil {
		fatalf("%v", err)
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		fatalf("%v", err)
	}
	return hex.EncodeToString(h.Sum(nil))[:8]
}

func (b *builder) fm(path, key string) string {
	s, _ := b.files.read(path)
	return fmGet(s, key)
}

// pageName: kirian.html / kirian-skins.html / kirian-skins.ja.html. lang ""
// means the language being built. The base language keeps the bare URL.
func (b *builder) pageName(slug, sub, lang string) string {
	n := slug
	if sub != "" {
		n += "-" + sub
	}
	if lang == "" {
		lang = b.cat.lang
	}
	if lang == base {
		return n + ".html"
	}
	return n + "." + lang + ".html"
}

// tplLine replaces the placeholders of head.html / foot.html.
func (b *builder) emitHead(w *strings.Builder, title, alts string) {
	dir := ""
	if langRTL(b.cat.lang) {
		dir = ` dir="rtl"`
	}
	for _, l := range b.headTpl {
		if strings.Contains(l, "__ALTS__") {
			if alts != "" {
				w.WriteString(alts + "\n")
			}
			continue
		}
		l = strings.ReplaceAll(l, "__TITLE__", title)
		l = strings.ReplaceAll(l, "__CSSVER__", b.cssver)
		l = strings.ReplaceAll(l, "__LANG__", b.cat.lang)
		l = strings.ReplaceAll(l, "__DIR__", dir)
		w.WriteString(strings.ReplaceAll(l, "__BASE__", "") + "\n")
	}
}

// emitFoot: the lightbox labels ride on the footer as data attributes; the
// base language emits none (store.js has the Czech strings built in).
func (b *builder) emitFoot(w *strings.Builder) {
	data := ""
	if b.cat.lang != base {
		for _, k := range []string{"dialog", "hint", "zoom_out", "zoom_in", "fit", "close", "open"} {
			data += " data-lb-" + strings.ReplaceAll(k, "_", "-") + `="` + attr(b.cat.t("lb."+k)) + `"`
		}
	}
	alt := attr(b.cat.t("foot.logo_alt"))
	for _, l := range b.footTpl {
		l = strings.ReplaceAll(l, "__JSVER__", b.jsver)
		l = strings.ReplaceAll(l, "__FOOTDATA__", data)
		l = strings.ReplaceAll(l, "__LOGO_ALT__", alt)
		w.WriteString(strings.ReplaceAll(l, "__BASE__", "") + "\n")
	}
}

// langSwitch: the flag row, a drop-down past three languages, or nothing for
// a single-language page.
func (b *builder) langSwitch(slug, sub string, langs []string) string {
	if len(langs) <= 1 {
		return ""
	}
	var w strings.Builder
	cur := b.cat.lang
	if len(langs) > 3 {
		fmt.Fprintf(&w, `<details class="lang-menu"><summary><img src="assets/img/flag-%s.svg" alt="" width="18" height="12"><span>%s</span></summary><ul>`, cur, esc(langName(cur)))
		for _, l := range langs {
			fmt.Fprintf(&w, `<li><a href="%s" hreflang="%s" lang="%s"`, b.pageName(slug, sub, l), l, l)
			if l == cur {
				w.WriteString(` aria-current="true"`)
			}
			fmt.Fprintf(&w, `><img src="assets/img/flag-%s.svg" alt="" width="18" height="12">%s</a></li>`, l, esc(langName(l)))
		}
		w.WriteString("</ul></details>")
		return w.String()
	}
	fmt.Fprintf(&w, `<nav class="lang-switch" aria-label="%s">`, esc(b.cat.t("nav.lang")))
	for _, l := range langs {
		fmt.Fprintf(&w, `<a href="%s" hreflang="%s" lang="%s"`, b.pageName(slug, sub, l), l, l)
		if l == cur {
			w.WriteString(` aria-current="true"`)
		}
		fmt.Fprintf(&w, `><img src="assets/img/flag-%s.svg" alt="" width="18" height="12">%s</a>`, l, esc(langName(l)))
	}
	w.WriteString("</nav>")
	return w.String()
}

// alts: the <link rel="alternate"> block for the head.
func (b *builder) alts(slug, sub string, langs []string) string {
	if len(langs) <= 1 {
		return ""
	}
	var w strings.Builder
	for _, l := range langs {
		fmt.Fprintf(&w, "  <link rel=\"alternate\" hreflang=\"%s\" href=\"%s\">\n", l, b.pageName(slug, sub, l))
	}
	fmt.Fprintf(&w, `  <link rel="alternate" hreflang="x-default" href="%s">`, b.pageName(slug, sub, base))
	return w.String()
}

func pageTop(back, label, lsw string) string {
	return fmt.Sprintf("<div class=\"page-top\"><a class=\"back-link\" href=\"%s\">%s</a>%s</div>\n", back, esc(label), lsw)
}

func (b *builder) iconHTML(slug, name string) string {
	if isFile(b.dist + "/icons/" + slug + ".png") {
		return fmt.Sprintf(`<img src="icons/%s.png" alt="%s">`, slug, name)
	}
	// `cut -c1`: the first character
	for _, r := range name {
		return string(r)
	}
	return ""
}

// badgesFrom: status badges first (featured, then `status`, the ready-made
// pilot badge or ""), then the platforms.
func (b *builder) badgesFrom(featured, status, desktop, mobile string) string {
	out := ""
	if featured == "true" {
		out += `<span class="badge featured">` + esc(b.cat.t("badge.featured")) + "</span>"
	}
	out += status
	for _, p := range ifsSplit(desktop, ",") {
		l := p
		switch p {
		case "macos":
			l = "macOS"
		case "windows":
			l = "Windows"
		case "linux":
			l = "Linux"
		}
		out += `<span class="badge">` + l + "</span>"
	}
	if mobile != "" {
		out += `<span class="badge">` + esc(b.cat.t("badge.mobile")) + "</span>"
	}
	return out
}

// downloads: buttons from dist/downloads/<slug>.tsv (links point straight at
// GitHub release assets). With store links an empty manifest is not "builds
// coming soon", so dl.empty is withheld.
func (b *builder) downloads(w *strings.Builder, slug, storeLinks string) {
	any := false
	if s, ok := b.files.read(b.dist + "/downloads/" + slug + ".tsv"); ok {
		for _, line := range readLines(s) {
			f := bashRead(line, "\t", 5)
			plat, url, size, tag := f[0], f[2], f[3], f[4]
			if plat == "" {
				continue
			}
			l := plat
			switch plat {
			case "macos", "windows", "linux", "android", "mod":
				l = b.cat.t("dl." + plat)
			}
			fmt.Fprintf(w, "<a class=\"dl-btn\" href=\"%s\" download>⬇ %s <span class=\"dl-meta\">%s · %s</span></a>\n", url, l, tag, size)
			any = true
		}
	}
	if !any && storeLinks == "" {
		fmt.Fprintf(w, "<p class=\"dl-empty\">%s</p>\n", esc(b.cat.t("dl.empty")))
	}
}

func (b *builder) storeLinks(meta string) string {
	var w strings.Builder
	icons := ""
	for _, kv := range [][2]string{{"play", ""}, {"web", ""}, {"appstore", "App Store"}, {"playstore", "Google Play"}, {"testflight", "TestFlight"}, {"contentdb", "ContentDB"}} {
		key, label := kv[0], kv[1]
		url := b.fm(meta, key)
		if url == "" {
			continue
		}
		switch key {
		case "play":
			fmt.Fprintf(&w, "<a class=\"dl-btn\" href=\"%s\">▶ %s</a>\n", url, esc(b.cat.t("dl.play")))
		case "web":
			host := url
			if i := strings.Index(host, "://"); i >= 0 {
				host = host[i+3:]
			}
			host = strings.TrimSuffix(host, "/")
			fmt.Fprintf(&w, "<a class=\"dl-btn\" href=\"%s\">🌐 %s</a>\n", url, host)
		case "appstore", "playstore":
			icons += fmt.Sprintf(`<a class="store-icon" href="%s" title="%s"><img src="assets/img/store-%s.svg" alt="" width="64" height="64"><span>%s</span></a>`, url, label, key, label)
		default:
			fmt.Fprintf(&w, "<a class=\"dl-btn secondary\" href=\"%s\">%s</a>\n", url, label)
		}
	}
	if icons != "" {
		fmt.Fprintf(&w, "<div class=\"store-icons\">%s</div>\n", icons)
	}
	return stripNL(w.String())
}

func (b *builder) shots(w *strings.Builder, slug, kind string) {
	dir := b.dist + "/screenshots/" + slug + "/" + kind
	any := false
	if isDir(dir) {
		fmt.Fprintf(w, `<div class="shots %s">`, kind)
		for _, f := range glob(dir, "") {
			if !isFile(f) {
				continue
			}
			n := filepath.Base(f)
			switch {
			case strings.HasSuffix(n, ".poster.jpg"):
				continue
			case strings.HasSuffix(n, ".mp4"):
				stem := strings.TrimSuffix(n, ".mp4")
				fmt.Fprintf(w, `<video class="shot-video" src="screenshots/%s/%s/%s" poster="screenshots/%s/%s/%s.poster.jpg" loop playsinline controls preload="metadata"></video>`, slug, kind, n, slug, kind, stem)
			default:
				fmt.Fprintf(w, `<img src="screenshots/%s/%s/%s" alt="" loading="lazy">`, slug, kind, n)
			}
			any = true
		}
		w.WriteString("</div>\n")
	}
	if !any {
		fmt.Fprintf(w, "<p class=\"shots-empty\">%s</p>\n", esc(b.cat.t("shots.empty."+kind)))
	}
}

// ---- app subpages (apps/<slug>/pages/<name>.html -> dist/<slug>-<name>.html) ----

// pageMeta reads a `<!-- key: value -->` header line.
func (b *builder) pageMeta(path, key string) string {
	s, _ := b.files.read(path)
	pre, suf := "<!-- "+key+": ", " -->"
	for _, l := range awkLines(s) {
		if len(l) >= len(pre)+len(suf) && strings.HasPrefix(l, pre) && strings.HasSuffix(l, suf) {
			return l[len(pre) : len(l)-len(suf)]
		}
	}
	return ""
}

// appPages: the base-language files; a translation is pages/<name>.<lang>.html.
func (b *builder) appPages(slug string) []string {
	var out []string
	for _, f := range glob(b.apps+"/"+slug+"/pages", ".html") {
		if !isFile(f) || strings.Contains(strings.TrimSuffix(filepath.Base(f), ".html"), ".") {
			continue
		}
		out = append(out, f)
	}
	return out
}

func appPageFile(basePage, lang string) string {
	if lang == base {
		return basePage
	}
	if f := strings.TrimSuffix(basePage, ".html") + "." + lang + ".html"; isFile(f) {
		return f
	}
	return ""
}

var (
	reBoard   = regexp.MustCompile(`__BOARD:([a-z0-9-]+)__`)
	reGesture = regexp.MustCompile(`__GESTURE:([0-9-]+)__`)
)

func (b *builder) appPageBody(w *strings.Builder, file string) {
	boards := filepath.Dir(file) + "/boards.tsv"
	s, _ := b.files.read(file)
	for _, line := range awkLines(s) {
		if (strings.HasPrefix(line, "<!-- title: ") || strings.HasPrefix(line, "<!-- intro: ")) && strings.HasSuffix(line, " -->") && len(line) >= len("<!-- title: ")+len(" -->") {
			continue
		}
		for {
			m := reBoard.FindStringSubmatchIndex(line)
			if m == nil {
				break
			}
			line = line[:m[0]] + b.boardSVG(boards, line[m[2]:m[3]]) + line[m[1]:]
		}
		for {
			m := reGesture.FindStringSubmatchIndex(line)
			if m == nil {
				break
			}
			line = line[:m[0]] + gestureSVG(line[m[2]:m[3]]) + line[m[1]:]
		}
		w.WriteString(line + "\n")
	}
}

func (b *builder) appPagesTeaser(w *strings.Builder, slug, lang string) {
	for _, bp := range b.appPages(slug) {
		f := appPageFile(bp, lang)
		if f == "" {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(bp), ".html")
		fmt.Fprintf(w, "<section class=\"section\"><h2>%s</h2>\n", esc(b.pageMeta(f, "title")))
		fmt.Fprintf(w, "<p class=\"skins-intro\">%s</p>\n", esc(b.pageMeta(f, "intro")))
		fmt.Fprintf(w, "<p class=\"skins-more\"><a href=\"%s\">%s →</a></p>\n</section>\n", b.pageName(slug, name, lang), esc(b.pageMeta(f, "title")))
	}
}

// ---- Czech name ordering ----

var nameKeyRepl = strings.NewReplacer(
	"Č", "c~", "č", "c~", "Ř", "r~", "ř", "r~", "Š", "s~", "š", "s~", "Ž", "z~", "ž", "z~",
	"Á", "a", "á", "a", "Ď", "d", "ď", "d", "É", "e", "é", "e", "Ě", "e", "ě", "e",
	"Í", "i", "í", "i", "Ň", "n", "ň", "n", "Ó", "o", "ó", "o", "Ť", "t", "ť", "t",
	"Ú", "u", "ú", "u", "Ů", "u", "ů", "u", "Ý", "y", "ý", "y",
)

// nameKey: alphabetical, Czech style. Accents do not count, except that
// č ř š ž follow c r s z; then ASCII lower-casing.
func nameKey(name string) string {
	k := []byte(nameKeyRepl.Replace(name))
	for i, c := range k {
		if c >= 'A' && c <= 'Z' {
			k[i] = c + 32
		}
	}
	return string(k)
}

// ---- file copies ----

func copyFile(src, dst string) {
	in, err := os.Open(src)
	if err != nil {
		fatalf("%v", err)
	}
	defer in.Close()
	st, _ := in.Stat()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, st.Mode().Perm()|0o200)
	if err != nil {
		fatalf("%v", err)
	}
	if _, err := io.Copy(out, in); err != nil {
		fatalf("%v", err)
	}
	if err := out.Close(); err != nil {
		fatalf("%v", err)
	}
}

// copyTree is `cp -R src/. dst/`: merges into dst, overwriting files.
func copyTree(src, dst string) {
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(t, 0o755)
		case d.Type()&os.ModeSymlink != 0:
			l, err := os.Readlink(p)
			if err != nil {
				return err
			}
			os.Remove(t)
			return os.Symlink(l, t)
		default:
			copyFile(p, t)
		}
		return nil
	})
	if err != nil {
		fatalf("copy %s: %v", src, err)
	}
}

func (b *builder) build() {
	for _, f := range []string{"head.html", "foot.html"} {
		s, ok := b.files.read(b.tpl + "/" + f)
		if !ok {
			fatalf("missing templates/%s", f)
		}
		if f == "head.html" {
			b.headTpl = awkLines(s)
		} else {
			b.footTpl = awkLines(s)
		}
	}
	b.cssver = hashf(b.root + "/assets/css/store.css")
	b.jsver = hashf(b.root + "/assets/js/store.js")
	b.cat = &catalog{lang: base, m: map[string]string{}}

	// ---- prepare dist ----
	must(os.MkdirAll(b.dist+"/icons", 0o755))
	for _, f := range glob(b.dist, ".html") {
		must(os.Remove(f))
	}
	must(os.RemoveAll(b.dist + "/assets"))
	copyTree(b.root+"/assets", b.dist+"/assets")
	// static/ is served from the site root exactly as committed
	if isDir(b.root + "/static") {
		copyTree(b.root+"/static", b.dist)
	}
	if _, err := os.Stat(b.dist + "/.nojekyll"); err != nil {
		writeFile(b.dist+"/.nojekyll", "")
	}
	if isFile(b.root + "/CNAME") {
		copyFile(b.root+"/CNAME", b.dist+"/CNAME")
	}
	// pages that static/ put at the root take part in the passes below
	for _, f := range glob(b.dist, ".html") {
		s, _ := os.ReadFile(f)
		b.pages[filepath.Base(f)] = string(s)
	}

	metas := glob(b.apps, "")
	var metaFiles []string
	for _, d := range metas {
		if isFile(d + "/meta.md") {
			metaFiles = append(metaFiles, d+"/meta.md")
		}
	}
	// per-app icons: a missing one falls back to the first letter silently on
	// the live store, so say it out loud
	for _, m := range metaFiles {
		d := filepath.Dir(m)
		slug := b.fm(m, "slug")
		if isFile(d + "/icon.png") {
			copyFile(d+"/icon.png", b.dist+"/icons/"+slug+".png")
		} else {
			warnf(b, "%s has no icon.png - store will show a letter tile", slug)
		}
	}
	// galleries are copied by directory name and looked up by slug, like before
	for _, g := range []string{"skins", "visuals", "fleets", "decks"} {
		for _, d := range glob(b.apps, "") {
			if !isDir(d + "/" + g) {
				continue
			}
			slug := filepath.Base(d)
			dst := b.dist + "/" + g + "/" + slug
			must(os.RemoveAll(dst))
			copyTree(d+"/"+g, dst)
			if g == "decks" && isFile(d+"/words.tsv") {
				copyFile(d+"/words.tsv", dst+"/words.tsv")
			}
		}
	}

	type app struct{ key, meta string }
	var order []app
	for _, m := range metaFiles {
		order = append(order, app{nameKey(b.fm(m, "name")), m})
	}
	sort.SliceStable(order, func(i, j int) bool {
		if order[i].key != order[j].key {
			return order[i].key < order[j].key
		}
		return order[i].key+"\t"+order[i].meta < order[j].key+"\t"+order[j].meta
	})

	// ---- per-app pages + index cards ----
	var cards strings.Builder
	azSeen := map[string]bool{}
	cardOf := map[string]string{} // slug + "." + lang -> index card in that language
	type fallback struct {
		az, featured, desktop, mobile, name, tagline, icon string
		pl                                                 pilot // resolved for the base language, like the card's link
	}
	fallbacks := map[string]fallback{}
	indexLangs := []string{base}
	var indexSlugs []string

	for _, a := range order {
		meta := a.meta
		appdir := filepath.Dir(meta)
		slug := b.fm(meta, "slug")
		name := b.fm(meta, "name")
		featured := b.fm(meta, "featured")
		icon := b.iconHTML(slug, name)
		langsRaw := b.fm(meta, "langs")
		if langsRaw == "" {
			langsRaw = base
		}
		langs := words(strings.ReplaceAll(langsRaw, ",", " "))
		indexLangs = append(indexLangs, langs...)
		indexSlugs = append(indexSlugs, slug)
		// A-Z jump row: the first card of each initial (of the sort key) gets an id
		azid := ""
		if k := a.key; k != "" && k[0] >= 'a' && k[0] <= 'z' {
			az := k[:1]
			if !azSeen[az] {
				azSeen[az] = true
				azid = ` id="az-` + az + `"`
			}
		}
		desktop, mobile := b.fm(meta, "desktop"), b.fm(meta, "mobile")
		fallbacks[slug] = fallback{azid, featured, desktop, mobile, name, b.fm(meta, "tagline"), icon,
			b.pilotOf(slug, b.fm(meta, "pilot"), base)}

		for _, lang := range langs {
			b.cat = b.loadCatalog(lang, b.tpl+"/i18n/"+base+".tsv", b.tpl+"/i18n/"+lang+".tsv", appdir+"/i18n/"+lang+".tsv")
			lmeta := meta
			if lang != base && isFile(appdir+"/i18n/"+lang+".md") {
				lmeta = appdir + "/i18n/" + lang + ".md"
			}
			fmL := func(key string) string {
				if v := b.fm(lmeta, key); v != "" {
					return v
				}
				return b.fm(meta, key)
			}
			lname := fmL("name")
			tagline := fmL("tagline")
			// the pilot badge rides on the index card and in the hero; the button is the hero's
			pl := b.pilotOf(slug, b.fm(meta, "pilot"), lang)
			badges := b.badgesFrom(featured, b.pilotBadge(pl), desktop, mobile)
			// a declared language without a meta translation shows the Czech text
			clang := ""
			if lang != base && lmeta == meta {
				clang = ` lang="` + base + `" dir="ltr"`
			}
			b.gsfx = ""
			if lang != base {
				b.gsfx = "." + lang
				if b.skinsHave(slug) {
					b.i18nGallery(slug, lang, appdir+"/i18n/"+lang+".tsv")
				}
			}
			lswApp := b.langSwitch(slug, "", langs)
			altApp := b.alts(slug, "", langs)

			if lang == base {
				fmt.Fprintf(&cards, "<a class=\"app-card\"%s href=\"%s\">\n  <div class=\"icon\">%s</div>\n  <h3 class=\"name\">%s</h3>\n  <p class=\"tagline\">%s</p>\n  <div class=\"badges\">%s</div>\n</a>\n",
					azid, b.pageName(slug, "", ""), icon, lname, tagline, badges)
			} else {
				cardOf[slug+"."+lang] = fmt.Sprintf("<a class=\"app-card\"%s href=\"%s\">\n  <div class=\"icon\">%s</div>\n  <h3 class=\"name\">%s</h3>\n  <p class=\"tagline\"%s>%s</p>\n  <div class=\"badges\">%s</div>\n</a>\n",
					azid, b.pageName(slug, "", ""), icon, lname, clang, tagline, badges)
			}

			// Smart App Banner: Safari on iPhone offers the App Store install bar
			headApp := altApp
			if m := reAppStoreID.FindStringSubmatch(b.fm(meta, "appstore")); m != nil {
				headApp += "\n  <meta name=\"apple-itunes-app\" content=\"app-id=" + m[1] + "\">"
			}

			// detail page
			var w strings.Builder
			b.emitHead(&w, b.cat.tf("title.app", lname), headApp)
			w.WriteString(pageTop(b.pageName("index", "", lang), b.cat.t("nav.all_apps"), lswApp))
			fmt.Fprintf(&w, "<section class=\"app-hero\">\n  <div class=\"icon\">%s</div>\n  <div>\n    <h1>%s</h1>\n    <p class=\"tagline\"%s>%s</p>\n    <div class=\"badges\">%s</div>\n%s  </div>\n</section>\n",
				icon, lname, clang, tagline, badges, b.pilotButton(pl))
			fmt.Fprintf(&w, "<section class=\"section\"><h2>%s</h2><div class=\"downloads\">\n", esc(b.cat.t("sec.downloads")))
			sl := b.storeLinks(meta)
			b.downloads(&w, slug, sl)
			if sl != "" {
				w.WriteString(sl + "\n")
			}
			w.WriteString("</div></section>\n")
			b.appPagesTeaser(&w, slug, lang)
			if b.skinsHave(slug) {
				b.skinsTeaser(&w, slug)
			}
			if b.visualsHave(slug) {
				b.visualsTeaser(&w, slug, lmeta, meta)
			}
			if b.fleetsHave(slug) {
				b.fleetsTeaser(&w, slug)
			}
			if b.decksHave(slug) {
				b.decks(&w, slug)
			}
			fmt.Fprintf(&w, "<section class=\"section\"><h2>%s</h2>\n", esc(b.cat.t("sec.shots_desktop")))
			b.shots(&w, slug, "desktop")
			w.WriteString("</section>\n")
			fmt.Fprintf(&w, "<section class=\"section\"><h2>%s</h2>\n", esc(b.cat.t("sec.shots_mobile")))
			b.shots(&w, slug, "mobile")
			w.WriteString("</section>\n")
			fmt.Fprintf(&w, "<section class=\"section\"><h2>%s</h2><div class=\"app-desc\"%s>\n", esc(b.cat.t("sec.description")), clang)
			lm, _ := b.files.read(lmeta)
			w.WriteString(mdToHTML(fmBody(lm)))
			w.WriteString("</div></section>\n")
			b.emitFoot(&w)
			b.pages[b.pageName(slug, "", "")] = w.String()

			backHref := b.pageName(slug, "", "")
			backLabel := b.cat.tf("nav.back_to", lname)

			if b.skinsHave(slug) {
				var w strings.Builder
				b.emitHead(&w, b.cat.tf("title.skins", lname), b.alts(slug, "skins", langs))
				w.WriteString(pageTop(backHref, backLabel, b.langSwitch(slug, "skins", langs)))
				b.skinsPage(&w, slug, lname)
				b.emitFoot(&w)
				b.pages[b.pageName(slug, "skins", "")] = w.String()
			}

			// visuals and fleets are single-language: their chrome lives in code
			if lang == base && b.visualsHave(slug) {
				var w strings.Builder
				b.emitHead(&w, lname+" — vizuály — olin.now", "")
				w.WriteString(pageTop(backHref, backLabel, ""))
				b.visualsPage(&w, slug, lname)
				b.emitFoot(&w)
				b.pages[slug+"-visuals.html"] = w.String()
			}

			for _, pb := range b.appPages(slug) {
				pg := appPageFile(pb, lang)
				if pg == "" {
					continue
				}
				pgName := strings.TrimSuffix(filepath.Base(pb), ".html")
				var pgLangs []string
				for _, l := range langs {
					if appPageFile(pb, l) != "" {
						pgLangs = append(pgLangs, l)
					}
				}
				var w strings.Builder
				b.emitHead(&w, lname+" — "+b.pageMeta(pg, "title")+" — olin.now", b.alts(slug, pgName, pgLangs))
				w.WriteString(pageTop(backHref, backLabel, b.langSwitch(slug, pgName, pgLangs)))
				fmt.Fprintf(&w, "<article class=\"rules\">\n<h1>%s — %s</h1>\n", esc(lname), esc(b.pageMeta(pg, "title")))
				b.appPageBody(&w, pg)
				w.WriteString("</article>\n")
				b.emitFoot(&w)
				b.pages[b.pageName(slug, pgName, "")] = w.String()
			}

			if lang == base && b.fleetsHave(slug) {
				var w strings.Builder
				b.emitHead(&w, lname+" — flotily a manévry — olin.now", "")
				w.WriteString(pageTop(backHref, backLabel, ""))
				b.fleetsPage(&w, slug, lname)
				b.emitFoot(&w)
				b.pages[slug+"-fleets.html"] = w.String()
			}
		}
	}

	pageOuts, pageURLs := b.standalonePages()

	// ---- index, one per language that at least one app ships ----
	indexLangs = langSort(indexLangs)
	for _, lang := range indexLangs {
		b.cat = b.loadCatalog(lang, b.tpl+"/i18n/"+base+".tsv", b.tpl+"/i18n/"+lang+".tsv")
		var w strings.Builder
		b.emitHead(&w, "Ananas&Bananas — olin.now", b.alts("index", "", indexLangs))
		w.WriteString(b.socialHTML(lang, pageOuts))
		fmt.Fprintf(&w, "<div class=\"page-top index-top\">%s%s</div>\n", b.azNav(azSeen), b.langSwitch("index", "", indexLangs))
		w.WriteString("<section class=\"app-grid\">\n")
		if lang == base {
			w.WriteString(cards.String())
		} else {
			for _, slug := range indexSlugs {
				if c, ok := cardOf[slug+"."+lang]; ok {
					w.WriteString(c)
					continue
				}
				f := fallbacks[slug]
				fmt.Fprintf(&w, "<a class=\"app-card\"%s href=\"%s\" hreflang=\"%s\">\n  <div class=\"icon\">%s</div>\n  <h3 class=\"name\">%s</h3>\n  <p class=\"tagline\" lang=\"%s\" dir=\"ltr\">%s</p>\n  <div class=\"badges\">%s</div>\n</a>\n",
					f.az, b.pageName(slug, "", base), base, f.icon, f.name, base, f.tagline, b.badgesFrom(f.featured, b.pilotBadge(f.pl), f.desktop, f.mobile))
			}
		}
		w.WriteString("</section>\n")
		b.emitFoot(&w)
		b.pages[b.pageName("index", "", lang)] = w.String()
	}

	names := make([]string, 0, len(b.pages))
	for n := range b.pages {
		names = append(names, n)
	}
	sort.Strings(names)

	// app pages, subpages and teasers embed screenshots by path too
	for _, n := range names {
		b.pages[n] = b.webpLinks(b.pages[n])
	}

	// ---- canonical links ----
	// Every page without one points at its https URL as listed in the sitemap.
	for _, n := range names {
		p := b.pages[n]
		if strings.Contains(p, `rel="canonical"`) {
			continue
		}
		cu := b.site + "/" + n
		if n == "index.html" {
			cu = b.site + "/"
		}
		var w strings.Builder
		done := false
		for _, l := range awkLines(p) {
			w.WriteString(l + "\n")
			if !done && strings.Contains(l, `<meta name="viewport"`) {
				w.WriteString(`  <link rel="canonical" href="` + cu + "\">\n")
				done = true
			}
		}
		b.pages[n] = w.String()
	}

	for _, n := range names {
		writeFile(b.dist+"/"+n, b.pages[n])
	}

	b.goPages(metaFiles)

	// ---- sitemap.xml + robots.txt ----
	var sm strings.Builder
	sm.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	fmt.Fprintf(&sm, "  <url><loc>%s/</loc></url>\n", b.site)
	for _, n := range names {
		if n == "index.html" || pageOuts[n] || strings.Contains(b.pages[n], `name="robots" content="noindex"`) {
			continue
		}
		fmt.Fprintf(&sm, "  <url><loc>%s/%s</loc></url>\n", b.site, n)
	}
	for _, u := range pageURLs {
		fmt.Fprintf(&sm, "  <url><loc>%s</loc></url>\n", u)
	}
	sm.WriteString("</urlset>\n")
	writeFile(b.dist+"/sitemap.xml", sm.String())
	// /cdn-cgi/l/ is Cloudflare's email-obfuscation link (404 for crawlers);
	// the .m4a files are game music that Seznam counts as broken pages
	writeFile(b.dist+"/robots.txt", fmt.Sprintf("User-agent: *\nAllow: /\nDisallow: /cdn-cgi/l/\nDisallow: /*.m4a$\n\nSitemap: %s/sitemap.xml\n", b.site))
}

var reAppStoreID = regexp.MustCompile(`^.*/id([0-9]+).*$`)

func must(err error) {
	if err != nil {
		fatalf("%v", err)
	}
}

// socialHTML is the row above the A-Z jump: tabs to the site's own pages
// (business, the book, pulse, Ol1n Pass, Spolu, the petition), then the channels as QR codes. A tab links to
// the page in the index's language when there is one, else English, else Czech.
func (b *builder) socialHTML(lang string, pageOuts map[string]bool) string {
	page := func(name string) string {
		if lang == base {
			return name + ".html"
		}
		for _, l := range []string{lang, "en"} {
			if pageOuts[name+"."+l+".html"] {
				return name + "." + l + ".html"
			}
		}
		return name + ".html"
	}
	tab := func(href, icon, label string) string {
		return fmt.Sprintf(`<a class="tab" href="%s"><span class="tile" aria-hidden="true">%s</span><span>%s</span></a>`, href, icon, esc(label))
	}
	return `<div class="social">` +
		tab(page("business"), iconBusiness, "Business") +
		tab("kniha/", iconBook, b.cat.t("nav.book")) +
		tab(page("pulse"), iconPulse, "Pulse") +
		tab(page("pass"), iconPass, "Ol1n Pass") +
		tab(page("spolu"), iconSpolu, "Spolu") +
		tab(page("petice"), iconPetice, "Petice") +
		`<a href="https://www.youtube.com/@Ol%C3%ADVo%C5%99echovsk%C3%BD" rel="me noopener"><img src="assets/img/qr-youtube.svg" width="88" height="88" alt=""><span>YouTube</span></a>` +
		`<a href="https://www.tiktok.com/@lioilsocial" rel="me noopener"><img src="assets/img/qr-tiktok.svg" width="88" height="88" alt=""><span>TikTok</span></a>` +
		"</div>\n"
}

const tabSVG = `<svg viewBox="0 0 24 24" width="40" height="40" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">`

const (
	iconBusiness = tabSVG + `<rect x="3" y="7" width="18" height="13" rx="2"/><path d="M9 7V5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2M3 13h18"/></svg>`
	iconBook     = tabSVG + `<path d="M4 5a1 1 0 0 1 1-1h5a2 2 0 0 1 2 2v14a2 2 0 0 0-2-2H4zM20 5a1 1 0 0 0-1-1h-5a2 2 0 0 0-2 2v14a2 2 0 0 1 2-2h6z"/></svg>`
	iconPulse    = tabSVG + `<path d="M3 12h4l2-5 4 10 2-5h6"/></svg>`
	iconPass     = tabSVG + `<path d="M3 8a2 2 0 0 0 2-2h14a2 2 0 0 0 2 2v8a2 2 0 0 0-2 2H5a2 2 0 0 0-2-2z"/><path d="M12 9l.9 1.9 2.1.3-1.5 1.5.4 2.1-1.9-1-1.9 1 .4-2.1-1.5-1.5 2.1-.3z"/></svg>`
	iconSpolu    = tabSVG + `<circle cx="9" cy="8" r="3"/><circle cx="17" cy="9" r="2.5"/><path d="M3 20a6 6 0 0 1 12 0M14.5 14.2A5 5 0 0 1 21 19"/></svg>`
	iconPetice   = tabSVG + `<path d="M6 3h9l4 4v14H6z"/><path d="M15 3v4h4M9 13h6M9 17h4"/></svg>`
)

// azNav: every letter is shown so the row never shifts; a letter no app
// starts with is a dimmed, unfocusable span.
func (b *builder) azNav(seen map[string]bool) string {
	var w strings.Builder
	fmt.Fprintf(&w, `<nav class="az-jump" aria-label="%s">`, esc(b.cat.t("nav.az")))
	for c := 'a'; c <= 'z'; c++ {
		l := string(c)
		u := strings.ToUpper(l)
		if seen[l] {
			fmt.Fprintf(&w, `<a href="#az-%s">%s</a>`, l, u)
		} else {
			fmt.Fprintf(&w, `<span aria-hidden="true">%s</span>`, u)
		}
	}
	w.WriteString("</nav>")
	return w.String()
}
