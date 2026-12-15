package main

// Helpers that reproduce the exact text semantics of the shell tools the old
// bash generator (scripts/build-site.sh) was built on: awk record splitting,
// `while read` field splitting, printf with a translator-supplied format,
// sort -n, cut -f. The site's bytes depend on these edge cases, so each one
// says which shell construct it stands in for.

import (
	"os"
	"sort"
	"strconv"
	"strings"
)

const sep = "\x1f" // the 0x1f delimiter build-site.sh used for TSV rows with empty columns

// awkLines splits text into records the way awk does with RS="\n": a final
// line without a newline is still a record, a trailing newline adds none.
func awkLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

// readLines is `while read ...; done < file`: only newline-terminated lines
// count, an unterminated last line is dropped by read.
func readLines(s string) []string {
	i := strings.LastIndexByte(s, '\n')
	if i < 0 {
		return nil
	}
	return strings.Split(s[:i], "\n")
}

// heredocLines is `while read ...; done <<EOF\n$(cmd)\nEOF`: the command
// substitution strips all trailing newlines and the here-document adds one.
func heredocLines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

// stripNL is `$(cmd)`: command substitution drops trailing newlines.
func stripNL(s string) string { return strings.TrimRight(s, "\n") }

func isIFSWhite(c byte) bool { return c == ' ' || c == '\t' || c == '\n' }

// bashRead splits one line into n variables like `IFS=<ifs> read -r v1 .. vn`
// in bash 4+/5 (the CI shell): leading IFS whitespace is skipped, every
// variable but the last takes one field, the last takes the rest of the line
// - except when the rest is exactly one field plus its delimiter, which bash
// then drops.
func bashRead(line, ifs string, n int) []string {
	out := make([]string, n)
	if ifs == "" {
		out[0] = line
		return out
	}
	isIFS := func(c byte) bool { return strings.IndexByte(ifs, c) >= 0 }
	white := func(c byte) bool { return isIFS(c) && isIFSWhite(c) }
	s := line
	for len(s) > 0 && white(s[0]) {
		s = s[1:]
	}
	// word takes one field off the front of s and the delimiter after it
	word := func(s string) (string, string) {
		i := 0
		for i < len(s) && !isIFS(s[i]) {
			i++
		}
		w := s[:i]
		s = s[i:]
		// bash get_word_from_string: skip the one delimiter, then any IFS
		// whitespace; a non-whitespace delimiter right after a whitespace
		// one belongs to the same delimiter
		if len(s) > 0 {
			wasWhite := white(s[0])
			s = s[1:]
			for len(s) > 0 && white(s[0]) {
				s = s[1:]
			}
			if wasWhite && len(s) > 0 && isIFS(s[0]) && !white(s[0]) {
				s = s[1:]
				for len(s) > 0 && white(s[0]) {
					s = s[1:]
				}
			}
		}
		return w, s
	}
	for i := 0; i < n-1; i++ {
		if s == "" {
			return out
		}
		out[i], s = word(s)
	}
	if s == "" {
		return out
	}
	w, rest := word(s)
	if rest == "" {
		out[n-1] = w
		return out
	}
	for len(s) > 0 && white(s[len(s)-1]) {
		s = s[:len(s)-1]
	}
	out[n-1] = s
	return out
}

// ifsSplit is an unquoted `for x in $var` with a non-whitespace IFS (badges_from
// splits on ','): every delimiter ends a field, an empty last field is dropped.
func ifsSplit(s, d string) []string {
	if s == "" {
		return nil
	}
	f := strings.Split(s, d)
	if f[len(f)-1] == "" {
		f = f[:len(f)-1]
	}
	return f
}

// words is unquoted word splitting with the default IFS.
func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' })
}

// cutF is `printf '%s' "$line" | cut -f<from>[-]`: a line without a tab is
// printed whole, missing fields are empty.
func cutF(line string, from int, toEnd bool) string {
	if !strings.Contains(line, "\t") {
		return line
	}
	f := strings.Split(line, "\t")
	if from > len(f) {
		return ""
	}
	if toEnd {
		return strings.Join(f[from-1:], "\t")
	}
	return f[from-1]
}

// grepCountNonEmpty is `grep -c .`.
func grepCountNonEmpty(s string) int {
	n := 0
	for _, l := range awkLines(s) {
		if l != "" {
			n++
		}
	}
	return n
}

// awkNum converts a string to a number the way awk does (strtod on its prefix).
func awkNum(s string) float64 {
	s = strings.TrimLeft(s, " \t\n")
	end := 0
	digits := false
	if end < len(s) && (s[end] == '+' || s[end] == '-') {
		end++
	}
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
		digits = true
	}
	if end < len(s) && s[end] == '.' {
		end++
		for end < len(s) && s[end] >= '0' && s[end] <= '9' {
			end++
			digits = true
		}
	}
	if !digits {
		return 0
	}
	if end < len(s) && (s[end] == 'e' || s[end] == 'E') {
		e := end + 1
		if e < len(s) && (s[e] == '+' || s[e] == '-') {
			e++
		}
		if e < len(s) && s[e] >= '0' && s[e] <= '9' {
			for e < len(s) && s[e] >= '0' && s[e] <= '9' {
				e++
			}
			end = e
		}
	}
	v, _ := strconv.ParseFloat(s[:end], 64)
	return v
}

// looksNumeric: awk treats a field or -v value that looks like a number as a
// "strnum", and == between two strnums compares numerically.
func looksNumeric(s string) bool {
	t := strings.Trim(s, " \t\n")
	if t == "" {
		return false
	}
	_, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return false
	}
	// ParseFloat also takes inf/nan/hex/underscores, awk's test does not
	for _, c := range t {
		if !(c >= '0' && c <= '9' || c == '.' || c == '-' || c == '+' || c == 'e' || c == 'E') {
			return false
		}
	}
	return true
}

func awkEq(a, b string) bool {
	if looksNumeric(a) && looksNumeric(b) {
		return awkNum(a) == awkNum(b)
	}
	return a == b
}

// awkFields is awk -F'\t' field splitting.
func awkFields(line string) []string {
	if line == "" {
		return nil
	}
	return strings.Split(line, "\t")
}

func field(f []string, i int) string { // awk $i, 1-based
	if i < 1 || i > len(f) {
		return ""
	}
	return f[i-1]
}

// sortNumKey is `sort -t<d> -kN,Nn`: numeric on one field, ties broken by
// comparing whole lines.
func sortNumKey(lines []string, d string, k int) {
	key := func(l string) float64 {
		f := strings.Split(l, d)
		if k > len(f) {
			return 0
		}
		return sortNum(f[k-1])
	}
	sort.SliceStable(lines, func(i, j int) bool {
		a, b := key(lines[i]), key(lines[j])
		if a != b {
			return a < b
		}
		return lines[i] < lines[j]
	})
}

// sortNum parses a number like sort -n: leading blanks, sign, digits, fraction.
func sortNum(s string) float64 {
	s = strings.TrimLeft(s, " \t")
	end := 0
	if end < len(s) && s[end] == '-' {
		end++
	}
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end < len(s) && s[end] == '.' {
		end++
		for end < len(s) && s[end] >= '0' && s[end] <= '9' {
			end++
		}
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(s[:end], "."), 64)
	if err != nil {
		return 0
	}
	return v
}

// bashPrintf is bash's printf with a format from a translation catalog:
// %s, %d and %% conversions, the format reused while arguments remain, and
// missing arguments printed as empty / 0.
func bashPrintf(format string, args ...string) string {
	var b strings.Builder
	ai := 0
	for {
		consumed := 0
		for i := 0; i < len(format); i++ {
			c := format[i]
			if c == '\\' && i+1 < len(format) {
				i++
				switch format[i] {
				case 'n':
					b.WriteByte('\n')
				case 't':
					b.WriteByte('\t')
				case '\\':
					b.WriteByte('\\')
				case '"':
					b.WriteByte('"')
				default:
					b.WriteByte('\\')
					b.WriteByte(format[i])
				}
				continue
			}
			if c != '%' || i+1 >= len(format) {
				b.WriteByte(c)
				continue
			}
			i++
			switch format[i] {
			case '%':
				b.WriteByte('%')
			case 's':
				if ai < len(args) {
					b.WriteString(args[ai])
					ai++
				}
				consumed++
			case 'd':
				v := int64(0)
				if ai < len(args) {
					v, _ = strconv.ParseInt(strings.TrimSpace(args[ai]), 10, 64)
					ai++
				}
				consumed++
				b.WriteString(strconv.FormatInt(v, 10))
			default:
				b.WriteByte('%')
				b.WriteByte(format[i])
			}
		}
		if consumed == 0 || ai >= len(args) {
			break
		}
	}
	return b.String()
}

// esc is html_escape in lib.sh: & < > only.
func esc(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, ">", "&gt;")
}

// attr is attr() in build-site.sh: esc plus the double quote.
func attr(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, ">", "&gt;")
}

// file cache: the old script re-read the same few files thousands of times
type fileCache struct{ m map[string]*string }

func (c *fileCache) read(path string) (string, bool) {
	if v, ok := c.m[path]; ok {
		if v == nil {
			return "", false
		}
		return *v, true
	}
	b, err := os.ReadFile(path)
	if err != nil {
		c.m[path] = nil
		return "", false
	}
	s := string(b)
	c.m[path] = &s
	return s, true
}

func (c *fileCache) forget(path string) { delete(c.m, path) }

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// glob is a shell glob `dir/*suffix`: sorted by byte value (the C/C.UTF-8
// collation of the CI runner), dotfiles excluded.
func glob(dir, suffix string) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		n := e.Name()
		if strings.HasPrefix(n, ".") || !strings.HasSuffix(n, suffix) {
			continue
		}
		out = append(out, dir+"/"+n)
	}
	sort.Strings(out)
	return out
}

func trimBlank(s string) string { return strings.Trim(s, " \t") }
