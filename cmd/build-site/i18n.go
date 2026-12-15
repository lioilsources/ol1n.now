package main

import (
	"sort"
	"strings"
)

// The base language: the site's own, and the one whose pages keep the bare
// `<slug>.html` URLs. Every other language falls back to it string by string.
const base = "cs"

var langNames = map[string]string{
	"cs": "Čeština", "ja": "日本語", "en": "English", "de": "Deutsch", "fr": "Français",
	"es": "Español", "it": "Italiano", "pl": "Polski", "pt-BR": "Português (Brasil)",
	"nl": "Nederlands", "hu": "Magyar", "hr": "Hrvatski", "uk": "Українська",
	"vi": "Tiếng Việt", "ko": "한국어", "ru": "Русский", "ar": "العربية", "ca": "Català",
	"da": "Dansk", "el": "Ελληνικά", "fi": "Suomi", "he": "עברית", "hi": "हिन्दी",
	"id": "Bahasa Indonesia", "ms": "Bahasa Melayu", "nb": "Norsk bokmål",
	"pt-PT": "Português (Portugal)", "ro": "Română", "sk": "Slovenčina", "sl": "Slovenščina",
	"sv": "Svenska", "th": "ไทย", "tr": "Türkçe", "zh-Hans": "简体中文", "zh-Hant": "繁體中文",
	"bn": "বাংলা", "gu": "ગુજરાતી", "kn": "ಕನ್ನಡ", "ml": "മലയാളം", "mr": "मराठी",
	"or": "ଓଡ଼ିଆ", "pa": "ਪੰਜਾਬੀ", "ta": "தமிழ்", "te": "తెలుగు", "ur": "اردو",
}

// langName is the language's own name for itself.
func langName(code string) string {
	if n, ok := langNames[code]; ok {
		return n
	}
	return code
}

func langRTL(code string) bool {
	switch code {
	case "ar", "he", "ur", "fa":
		return true
	}
	return false
}

// langSort: the base language, English, then the rest by code; duplicates dropped.
func langSort(codes []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, c := range codes {
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	rank := func(c string) int {
		switch c {
		case base:
			return 0
		case "en":
			return 1
		}
		return 2
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		if strings.ToLower(a) != strings.ToLower(b) {
			return strings.ToLower(a) < strings.ToLower(b)
		}
		return a < b
	})
	return out
}

// i18nKey: the bash version stored keys as shell variable names, so every
// byte outside [A-Za-z0-9_] became `_`. Keys that collide that way collided
// there too, so lookups go through the same mapping.
func i18nKey(k string) string {
	b := []byte(k)
	for i, c := range b {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			b[i] = '_'
		}
	}
	return string(b)
}

// catalog is one loaded language: base catalog, then the language, then the
// app override; later files win.
type catalog struct {
	lang string
	m    map[string]string
}

func (b *builder) loadCatalog(lang string, files ...string) *catalog {
	c := &catalog{lang: lang, m: map[string]string{}}
	for _, f := range files {
		s, ok := b.files.read(f)
		if !ok {
			continue
		}
		for _, line := range readLines(s) {
			kv := bashRead(line, "\t", 2)
			k, v := kv[0], kv[1]
			if k == "" || strings.HasPrefix(k, "#") || v == "" {
				continue
			}
			c.m[i18nKey(k)] = v
		}
	}
	return c
}

// t returns the translated string, or the key itself when nothing defines it.
func (c *catalog) t(key string) string {
	if v, ok := c.m[i18nKey(key)]; ok && v != "" {
		return v
	}
	return key
}

// tf uses the translated string as a printf format.
func (c *catalog) tf(key string, args ...string) string {
	return stripNL(bashPrintf(c.t(key), args...))
}

// tOr: the catalog string, or the fallback when no catalog has the key.
func (c *catalog) tOr(key, fallback string) string {
	v := stripNL(c.t(key))
	if v == key {
		return fallback
	}
	return v
}
