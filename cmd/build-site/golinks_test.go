package main

import (
	"strings"
	"testing"
)

func TestGoPage(t *testing.T) {
	both := goPage("https://olin.now", "kirian", "Kirian", "6774868017", "com.ab.kiran")
	for _, want := range []string{
		`id="ios" href="https://apps.apple.com/app/id6774868017?pt=128849798&amp;ct=qr&amp;mt=8"`,
		`id="android" href="https://play.google.com/store/apps/details?id=com.ab.kiran&amp;referrer=utm_source%3Dqr%26utm_medium%3Dgo"`,
		`id="page" href="/kirian.html"`,
		`name="robots" content="noindex"`,
	} {
		if !strings.Contains(both, want) {
			t.Errorf("missing %s in\n%s", want, both)
		}
	}
	none := goPage("https://olin.now", "rajon", "Rajón", "", "")
	if strings.Contains(none, `id="ios"`) || strings.Contains(none, `id="android"`) {
		t.Error("an app outside the stores links a store")
	}
}

func TestGoPagesBuilt(t *testing.T) {
	_, page := buildFixture(t)
	if !strings.Contains(page("go/alpha.html"), `href="/alpha.html"`) {
		t.Error("go/alpha.html does not fall back to the app page")
	}
	if strings.Contains(page("sitemap.xml"), "/go/") {
		t.Error("redirect pages must stay out of the sitemap")
	}
}
