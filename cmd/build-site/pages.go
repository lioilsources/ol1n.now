package main

// Standalone pages (pages/<name>.html -> dist/<name>.html): hand-written body
// fragments wrapped in the store's head/foot. Leading `<!-- key: value -->`
// lines carry the title, the meta description and the contact address; the
// address is kept as two halves (email-user, email-domain) so that no
// harvestable `x@y` string sits in this public repo.
//
// Translations are whole files next to the source, pages/<name>.<lang>.html.
// The base language keeps the bare URL; each language gets a canonical URL
// without .html, hreflang alternates, Open Graph tags and a language menu in
// place of __LANGS__. The body may also use __URL__, __LANG__ and __OGIMAGE__.

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var pageLangs = []string{"cs", "en", "de", "fr", "es", "it", "nl", "pl", "hu", "uk", "pt-BR", "vi", "ja", "ko"} // menu order

func ogLocale(l string) string {
	switch l {
	case "cs":
		return "cs_CZ"
	case "en":
		return "en_GB"
	case "de":
		return "de_DE"
	case "fr":
		return "fr_FR"
	case "es":
		return "es_ES"
	case "it":
		return "it_IT"
	case "pl":
		return "pl_PL"
	case "pt-BR":
		return "pt_BR"
	case "ja":
		return "ja_JP"
	case "nl":
		return "nl_NL"
	case "hu":
		return "hu_HU"
	case "uk":
		return "uk_UA"
	case "vi":
		return "vi_VN"
	case "ko":
		return "ko_KR"
	}
	return l
}

var (
	// Czech and Polish typography: a one-letter preposition or conjunction
	// never ends a line. Two passes because matches cannot overlap ("a v lese").
	reNbsp1 = regexp.MustCompile(` ([ksvzouaiwKSVZOUAIW]) `)
	reNbsp2 = regexp.MustCompile(`&nbsp;([ksvzouaiwKSVZOUAIW]) `)
)

// nbsp applies the rule outside <script> ranges, with sed's range semantics:
// the end of a /<script/,/<\/script>/ range is looked for from the next line
// on, so a one-line <script>…</script> keeps the range open until the next
// line that closes a script.
func nbsp(lines []string) []string {
	in := false
	for i, l := range lines {
		if in {
			if strings.Contains(l, "</script>") {
				in = false
			}
			continue
		}
		if strings.Contains(l, "<script") {
			in = true
			continue
		}
		l = reNbsp1.ReplaceAllString(l, " ${1}&nbsp;")
		lines[i] = reNbsp2.ReplaceAllString(l, "&nbsp;${1}&nbsp;")
	}
	return lines
}

func (b *builder) standalonePages() (map[string]bool, []string) {
	b.site = "https://olin.now"
	if s, ok := b.files.read(b.root + "/CNAME"); ok {
		if h := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f' {
				return -1
			}
			return r
		}, s); h != "" {
			b.site = "https://" + h
		}
	}
	pageFile := func(n, l string) string {
		if l == base {
			return n + ".html"
		}
		return n + "." + l + ".html"
	}
	pageCanon := func(n, l string) string {
		if l == base {
			return b.site + "/" + n
		}
		return b.site + "/" + n + "." + l
	}
	outs := map[string]bool{}
	var urls []string

	for _, page := range glob(b.root+"/pages", ".html") {
		pname := strings.TrimSuffix(filepath.Base(page), ".html")
		if strings.Contains(pname, ".") {
			continue // a translation, built with its source
		}
		langs := []string{base}
		for _, l := range pageLangs {
			if l != base && isFile(b.root+"/pages/"+pname+"."+l+".html") {
				langs = append(langs, l)
			}
		}
		// a visitor whose language is not on the list gets English, not Czech
		xdef := base
		for _, l := range langs {
			if l == "en" {
				xdef = "en"
			}
		}
		css := ""
		if cssPath := b.root + "/assets/css/" + pname + ".css"; isFile(cssPath) {
			css = `<link rel="stylesheet" href="assets/css/` + pname + ".css?v=" + hashf(cssPath) + `">`
		}

		for _, l := range langs {
			src := b.root + "/pages/" + pageFile(pname, l)
			out := pageFile(pname, l)
			canon := pageCanon(pname, l)
			ptitle := b.pageMeta(src, "title")
			pdesc := b.pageMeta(src, "description")
			pmail := b.pageMeta(src, "email-user") + "@" + b.pageMeta(src, "email-domain")
			ogimg := ""
			// A hand-made JPG (artwork) wins over the PNG that `make og` renders.
			for _, o := range []string{"assets/img/og/" + pname + "." + l + ".jpg", "assets/img/og/" + pname + ".jpg",
				"assets/img/og/" + pname + "." + l + ".png", "assets/img/og/" + pname + ".png"} {
				if isFile(b.root + "/" + o) {
					ogimg = b.site + "/" + o
					break
				}
			}

			head := "  <meta name=\"description\" content=\"" + attr(pdesc) + "\">\n  <link rel=\"canonical\" href=\"" + canon + "\">"
			if len(langs) > 1 {
				for _, a := range langs {
					head += "\n  <link rel=\"alternate\" hreflang=\"" + a + "\" href=\"" + pageCanon(pname, a) + "\">"
				}
				head += "\n  <link rel=\"alternate\" hreflang=\"x-default\" href=\"" + pageCanon(pname, xdef) + "\">"
			}
			head += "\n  <meta name=\"theme-color\" content=\"#000000\">" +
				"\n  <meta property=\"og:type\" content=\"website\">" +
				"\n  <meta property=\"og:site_name\" content=\"olin.now\">" +
				"\n  <meta property=\"og:title\" content=\"" + attr(ptitle) + "\">" +
				"\n  <meta property=\"og:description\" content=\"" + attr(pdesc) + "\">" +
				"\n  <meta property=\"og:url\" content=\"" + canon + "\">" +
				"\n  <meta property=\"og:locale\" content=\"" + ogLocale(l) + "\">"
			for _, a := range langs {
				if a != l {
					head += "\n  <meta property=\"og:locale:alternate\" content=\"" + ogLocale(a) + "\">"
				}
			}
			if ogimg != "" {
				head += "\n  <meta property=\"og:image\" content=\"" + ogimg + "\">" +
					"\n  <meta property=\"og:image:width\" content=\"1200\">" +
					"\n  <meta property=\"og:image:height\" content=\"630\">" +
					"\n  <meta name=\"twitter:card\" content=\"summary_large_image\">"
			}
			if css != "" {
				head += "\n  " + css
			}

			menu := ""
			if len(langs) > 1 {
				menu = `<details class="lang-menu"><summary><img src="assets/img/flag-` + l + `.svg" alt="" width="18" height="12"><span>` + langName(l) + `</span></summary><ul>`
				for _, a := range langs {
					cur := ""
					if a == l {
						cur = ` aria-current="true"`
					}
					menu += `<li><a href="` + pageFile(pname, a) + `" hreflang="` + a + `" lang="` + a + `"` + cur + `><img src="assets/img/flag-` + a + `.svg" alt="" width="18" height="12">` + langName(a) + `</a></li>`
				}
				menu += "</ul></details>"
			}

			// the catalog is for the footer
			b.cat = b.loadCatalog(l, b.tpl+"/i18n/"+base+".tsv", b.tpl+"/i18n/"+l+".tsv")
			var w strings.Builder
			b.emitHead(&w, ptitle, head)
			s, _ := b.files.read(src)
			var body []string
			for _, line := range awkLines(s) {
				if strings.HasPrefix(line, "<!-- title: ") || strings.HasPrefix(line, "<!-- description: ") || strings.HasPrefix(line, "<!-- email-") {
					continue
				}
				line = strings.ReplaceAll(line, "__EMAIL__", pmail)
				line = strings.ReplaceAll(line, "__LANGS__", menu)
				line = strings.ReplaceAll(line, "__URL__", canon)
				line = strings.ReplaceAll(line, "__LANG__", l)
				line = strings.ReplaceAll(line, "__OGIMAGE__", ogimg)
				body = append(body, line)
			}
			// the replacements may have added newlines (the menu has none, but
			// keep line semantics identical to the awk | sed pipe)
			body = awkLines(strings.Join(body, "\n") + "\n")
			if l == "cs" || l == "pl" {
				body = nbsp(body)
			}
			for _, line := range body {
				w.WriteString(line + "\n")
			}
			b.emitFoot(&w)
			html := b.webpLinks(w.String())
			// these pages borrow the store's screenshots by path; a renamed raw
			// file would otherwise ship as a broken image unnoticed
			for _, m := range reSrc.FindAllStringSubmatch(html, -1) {
				p := m[1]
				if i := strings.IndexByte(p, '?'); i >= 0 {
					p = p[:i]
				}
				if strings.HasPrefix(p, "http") || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "data:") {
					continue
				}
				if !isFile(b.dist + "/" + p) {
					warnf(b, "%s references missing %s", out, p)
				}
			}
			b.pages[out] = html
			outs[out] = true
			urls = append(urls, canon)
		}
	}
	return outs, urls
}

var reSrc = regexp.MustCompile(`src="([^"]*)"`)

var reShotPath = func() *regexp.Regexp {
	r := regexp.MustCompile(`screenshots/[^"' )]+\.(png|jpe?g)`)
	r.Longest() // grep -o is leftmost-longest
	return r
}()

// webpLinks: hand-written pages name screenshots by their raw file name; the
// web copies are WebP. Point each link at the .webp copy when it exists and
// the original does not.
func (b *builder) webpLinks(html string) string {
	seen := map[string]bool{}
	var paths []string
	for _, line := range awkLines(html) {
		for _, p := range reShotPath.FindAllString(line, -1) {
			if !seen[p] {
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}
	sort.Strings(paths)
	for _, p := range paths {
		if strings.HasSuffix(p, ".poster.jpg") {
			continue
		}
		w := p[:strings.LastIndexByte(p, '.')] + ".webp"
		if isFile(b.dist+"/"+w) && !exists(b.dist+"/"+p) {
			html = strings.ReplaceAll(html, p, w)
		}
	}
	return html
}

// exists is `[ -f ]` for the negated test: a directory does not count either.
func exists(p string) bool { return isFile(p) }
