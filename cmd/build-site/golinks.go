package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// appleProvider is the App Analytics provider token of the developer account;
// with it the `ct` campaign shows up in App Store Connect.
const appleProvider = "128849798"

var rePlayPackage = regexp.MustCompile(`[?&]id=([A-Za-z0-9_.]+)`)

// goPages writes dist/go/<slug>.html, served as olin.now/go/<slug>: one address
// (and one printed QR code) per app for both stores. A phone goes straight to
// its store; a phone whose store does not have the app, and every computer, gets
// the app's page. `?src=` names the place the link was seen at and becomes the
// campaign in App Analytics and the Play referrer.
func (b *builder) goPages(metaFiles []string) {
	dir := b.dist + "/go"
	must(os.RemoveAll(dir))
	must(os.MkdirAll(dir, 0o755))
	for _, meta := range metaFiles {
		slug := b.fm(meta, "slug")
		ios, play := "", ""
		if m := reAppStoreID.FindStringSubmatch(b.fm(meta, "appstore")); m != nil {
			ios = m[1]
		}
		if m := rePlayPackage.FindStringSubmatch(b.fm(meta, "playstore")); m != nil {
			play = m[1]
		}
		writeFile(filepath.Join(dir, slug+".html"), goPage(b.site, slug, b.fm(meta, "name"), ios, play))
	}
}

func goPage(site, slug, name, ios, play string) string {
	links := ""
	if ios != "" {
		links += fmt.Sprintf(`<p><a id="ios" href="https://apps.apple.com/app/id%s?pt=%s&amp;ct=qr&amp;mt=8">App Store</a></p>`+"\n", ios, appleProvider)
	}
	if play != "" {
		links += fmt.Sprintf(`<p><a id="android" href="https://play.google.com/store/apps/details?id=%s&amp;referrer=utm_source%%3Dqr%%26utm_medium%%3Dgo">Google Play</a></p>`+"\n", play)
	}
	return strings.NewReplacer("__NAME__", esc(name), "__SITE__", site, "__SLUG__", slug, "__LINKS__", links).Replace(goTpl)
}

const goTpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<link rel="canonical" href="__SITE__/__SLUG__.html">
<title>__NAME__ | olin.now</title>
<style>body{margin:0;min-height:100vh;display:grid;place-content:center;text-align:center;background:#111;color:#eee;font:18px/1.5 system-ui,sans-serif}a{color:#7bd389}</style>
</head>
<body>
<h1>__NAME__</h1>
__LINKS__<p><a id="page" href="/__SLUG__.html">olin.now</a></p>
<script>
(function () {
  var m = /[?&]src=([A-Za-z0-9_-]{1,30})(?:&|$)/.exec(location.search);
  var src = m ? m[1] : "qr";
  var ios = document.getElementById("ios"), android = document.getElementById("android");
  if (ios) ios.href = ios.href.replace("ct=qr", "ct=" + src);
  if (android) android.href = android.href.replace("utm_source%3Dqr", "utm_source%3D" + src);
  var ua = navigator.userAgent || "";
  // iPadOS reports itself as a Mac; a touch screen gives it away.
  var isIos = /iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1);
  var to = isIos ? ios : /Android/.test(ua) ? android : null;
  location.replace((to || document.getElementById("page")).href);
})();
</script>
</body>
</html>
`
