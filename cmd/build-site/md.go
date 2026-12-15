package main

import (
	"regexp"
	"strings"
)

// isFMDelim matches awk's /^---[ \t]*$/.
func isFMDelim(l string) bool {
	return strings.HasPrefix(l, "---") && strings.Trim(l[3:], " \t") == ""
}

// fmGet is fm_get in lib.sh: the first `key: value` between the first two
// `---` lines, key and value trimmed of blanks.
func fmGet(content, want string) string {
	n := 0
	for _, l := range awkLines(content) {
		if isFMDelim(l) {
			n++
			continue
		}
		if n == 1 {
			i := strings.IndexByte(l, ':')
			if i > 0 && trimBlank(l[:i]) == want {
				return trimBlank(l[i+1:])
			}
		}
	}
	return ""
}

// fmBody is fm_body in lib.sh: every line after the second `---`, minus any
// further `---` lines.
func fmBody(content string) []string {
	n := 0
	var out []string
	for _, l := range awkLines(content) {
		if isFMDelim(l) {
			n++
			continue
		}
		if n >= 2 {
			out = append(out, l)
		}
	}
	return out
}

var (
	reMdLink   = regexp.MustCompile(`\[[^\]]+\]\([^)]+\)`)
	reMdBold   = regexp.MustCompile(`\*\*[^*]+\*\*`)
	reMdCode   = regexp.MustCompile("`[^`]+`")
	reMdH3     = regexp.MustCompile(`^[ \t]*###[ \t]+`)
	reMdItem   = regexp.MustCompile(`^[ \t]*([0-9]+\.|[-*])[ \t]+`)
	reMdOlItem = regexp.MustCompile(`^[ \t]*[0-9]+\.`)
)

// mdInline: links first, then **bold**, then `code`, each replaced one match
// at a time from the start of the string like the awk while(match()) loops.
func mdInline(s string) string {
	for {
		loc := reMdLink.FindStringIndex(s)
		if loc == nil {
			break
		}
		m := s[loc[0]:loc[1]]
		p := strings.Index(m, "](")
		txt := m[1:p]
		url := m[p+2 : len(m)-1]
		s = s[:loc[0]] + `<a href="` + url + `">` + txt + "</a>" + s[loc[1]:]
	}
	for {
		loc := reMdBold.FindStringIndex(s)
		if loc == nil {
			break
		}
		s = s[:loc[0]] + "<strong>" + s[loc[0]+2:loc[1]-2] + "</strong>" + s[loc[1]:]
	}
	for {
		loc := reMdCode.FindStringIndex(s)
		if loc == nil {
			break
		}
		s = s[:loc[0]] + "<code>" + s[loc[0]+1:loc[1]-1] + "</code>" + s[loc[1]:]
	}
	return s
}

// mdNoSpace: the first two bytes of a UTF-8 sequence are CJK (E3-E9),
// fullwidth (EF BC/BD) or Thai (E0 B8/B9).
func mdNoSpace(c string) bool {
	if c == "" {
		return false
	}
	b1 := c[0]
	var b2 byte
	has2 := len(c) >= 2
	if has2 {
		b2 = c[1]
	}
	return (b1 >= 0xe3 && b1 <= 0xe9) || (b1 == 0xef && has2 && (b2 == 0xbc || b2 == 0xbd)) ||
		(b1 == 0xe0 && has2 && (b2 == 0xb8 || b2 == 0xb9))
}

// mdJoin glues a soft-wrapped line on: a space, or nothing between two
// CJK/Thai characters.
func mdJoin(a, b string) string {
	if a == "" {
		return b
	}
	t := strings.TrimRight(a, " \t")
	u := strings.TrimLeft(b, " \t")
	if len(t) >= 3 && mdNoSpace(t[len(t)-3:]) {
		head := u
		if len(head) > 3 {
			head = head[:3]
		}
		if mdNoSpace(head) {
			return t + u
		}
	}
	return a + " " + b
}

func isBlankLine(l string) bool { return strings.Trim(l, " \t") == "" }

// mdToHTML is md_to_html in lib.sh, byte for byte.
func mdToHTML(lines []string) string {
	var out strings.Builder
	buf, item, listtag := "", "", ""
	flush := func() {
		if buf != "" {
			out.WriteString("<p>" + mdInline(buf) + "</p>\n")
			buf = ""
		}
	}
	flushItem := func() {
		if item != "" {
			out.WriteString("<li>" + mdInline(item) + "</li>\n")
			item = ""
		}
	}
	endList := func() {
		flushItem()
		if listtag != "" {
			out.WriteString("</" + listtag + ">\n")
			listtag = ""
		}
	}
	for _, raw := range lines {
		if isBlankLine(raw) {
			flush()
			endList()
			continue
		}
		line := esc(raw)
		if reMdH3.MatchString(raw) {
			flush()
			endList()
			line = reMdH3.ReplaceAllLiteralString(line, "")
			line = strings.TrimRight(line, " \t")
			out.WriteString("<h3>" + mdInline(line) + "</h3>\n")
			continue
		}
		if reMdItem.MatchString(raw) {
			flush()
			want := "ul"
			if reMdOlItem.MatchString(raw) {
				want = "ol"
			}
			flushItem()
			if listtag != want {
				endList()
				out.WriteString("<" + want + ">\n")
				listtag = want
			}
			item = reMdItem.ReplaceAllLiteralString(line, "")
			continue
		}
		if listtag != "" {
			item = mdJoin(item, strings.TrimLeft(line, " \t"))
			continue
		}
		buf = mdJoin(buf, line)
	}
	flush()
	endList()
	return out.String()
}
