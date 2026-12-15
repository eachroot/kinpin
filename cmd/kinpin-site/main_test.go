package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestPublicSite(t *testing.T) {
	src := os.DirFS("../../settings")
	out := t.TempDir()
	if err := build(src, out); err != nil {
		t.Fatal(err)
	}
	if err := build(src, out); err == nil {
		t.Fatal("must refuse to publish a directory containing stale files")
	}
	for _, name := range []string{"console.js", "admin-activation.js", "settings.css", "brand.html", "index.js"} {
		if _, err := os.Stat(filepath.Join(out, name)); !os.IsNotExist(err) {
			t.Fatalf("unexpected private asset %s", name)
		}
	}
	html, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"KinPin", "https://kinpin.eachroot.org/", "https://github.com/eachroot/kinpin", "https://kinpin.eachroot.com/console", service + "/activate", service + "/settings", service + "/healthz"} {
		if !strings.Contains(string(html), want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, bad := range []string{"{{", "#ZgotmplZ", "https://pin.ethna.me/", "github.com/puremixlab/", "Kinpage", "<form", `href="/`, `src="/`, `poster="/`} {
		if strings.Contains(string(html), bad) {
			t.Errorf("unexpected content %q", bad)
		}
	}
	asset := regexp.MustCompile(`["']\./([^"'#?]+)`)
	for _, name := range []string{"index.html", "home.css", "home.js"} {
		data, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range asset.FindAllStringSubmatch(string(data), -1) {
			if stat, err := os.Stat(filepath.Join(out, m[1])); err != nil || !stat.Mode().IsRegular() {
				t.Errorf("%s has a broken reference %s", name, m[1])
			}
		}
	}
}
