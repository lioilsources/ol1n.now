package main

import (
	"reflect"
	"testing"
)

func TestBashRead(t *testing.T) {
	cases := []struct {
		line, ifs string
		n         int
		want      []string
	}{
		{"\tk\t\tv x\ty\t\t", "\t", 2, []string{"k", "v x\ty"}},
		{"k", "\t", 2, []string{"k", ""}},
		{"1" + sep + "2" + sep, sep, 2, []string{"1", "2"}}, // bash 5 drops the lone trailing delimiter
		{"1" + sep + "2" + sep + "3", sep, 2, []string{"1", "2" + sep + "3"}},
		{sep + "1", sep, 2, []string{"", "1"}},
		{"a" + sep + sep + "c", sep, 3, []string{"a", "", "c"}},
	}
	for _, c := range cases {
		if got := bashRead(c.line, c.ifs, c.n); !reflect.DeepEqual(got, c.want) {
			t.Errorf("bashRead(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

func TestBashPrintf(t *testing.T) {
	if got := bashPrintf("%s skins for %s.", "18", "Kirian"); got != "18 skins for Kirian." {
		t.Error(got)
	}
	// the format is reused while arguments remain, like bash printf
	if got := bashPrintf("[%s]", "a", "b"); got != "[a][b]" {
		t.Error(got)
	}
	if got := bashPrintf("no key", "x"); got != "no key" {
		t.Error(got)
	}
}

func TestMdToHTML(t *testing.T) {
	in := []string{"### Head", "one **bold**", "line [a](b)", "", "- x", "  more", "1. y", "日本", "語"}
	want := "<h3>Head</h3>\n<p>one <strong>bold</strong> line <a href=\"b\">a</a></p>\n" +
		"<ul>\n<li>x more</li>\n</ul>\n<ol>\n<li>y 日本語</li>\n</ol>\n"
	if got := mdToHTML(in); got != want {
		t.Errorf("got %q", got)
	}
}

func TestNameKey(t *testing.T) {
	if nameKey("Čáp") != "c~ap" || nameKey("Zebra") != "zebra" {
		t.Error(nameKey("Čáp"))
	}
}
