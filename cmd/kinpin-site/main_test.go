package main

import (
	"bytes"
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
	ico, err := os.ReadFile(filepath.Join(out, "favicon.ico"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ico, []byte{0, 0, 1, 0, 4, 0}) || len(ico) <= 6+4*16 {
		t.Fatal("expected a root ICO with four image entries")
	}
	for i, size := range []byte{16, 32, 48, 64} {
		entry := ico[6+16*i:]
		if entry[0] != size || entry[1] != size {
			t.Errorf("missing %dx%d favicon", size, size)
		}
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
			target := filepath.Join(out, m[1])
			if strings.HasSuffix(m[1], "/") {
				target = filepath.Join(target, "index.html")
			}
			if stat, err := os.Stat(target); err != nil || !stat.Mode().IsRegular() {
				t.Errorf("%s has a broken reference %s", name, m[1])
			}
		}
	}
}

func TestLocales(t *testing.T) {
	out := t.TempDir()
	if err := build(os.DirFS("../../settings"), out); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "zh-CN"} {
		dir, prefix, alt := "", "./", "./zh/"
		if lang == "zh-CN" {
			dir, prefix, alt = "zh/", "../", "../"
		}
		html, err := os.ReadFile(filepath.Join(out, dir, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		js, err := os.ReadFile(filepath.Join(out, dir, "home.js"))
		if err != nil {
			t.Fatal(err)
		}
		if lang == "en" && (untranslated.Match(js) || !strings.Contains(string(html), "IPFS site pinning")) {
			t.Error("incomplete English version")
		}
		if lang == "zh-CN" && !strings.Contains(string(html), "IPFS 站点固定") {
			t.Error("missing Chinese page")
		}
		fallback := `<link rel="icon" type="image/x-icon" sizes="16x16 32x32 48x48 64x64" href="` + prefix + `favicon.ico"`
		preferred := `<link rel="icon" type="image/svg+xml" sizes="any" href="` + prefix + `assets/kinpin.svg"`
		if i, j := strings.Index(string(html), fallback), strings.Index(string(html), preferred); i < 0 || j <= i {
			t.Errorf("%s must link the ICO fallback before the preferred SVG", lang)
		}
		for _, part := range []string{
			`<html lang="` + lang + `"`, `rel="canonical" href="` + site + dir + `"`,
			`class="site-language" href="` + alt + `"`, prefix + "home.css",
			"https://eachroot.org/" + dir, "https://kinpage.eachroot.org/" + dir,
			"https://docs.eachroot.org/" + dir + "kinpin/connect.html",
			"https://kinlink.eachroot.org/" + dir, "https://kintalk.eachroot.org/" + dir,
			service + "/console", service + "/settings", service + "/activate",
		} {
			if !strings.Contains(string(html), part) {
				t.Errorf("%s missing %q", lang, part)
			}
		}
		if !strings.Contains(string(js), prefix+"assets/icons/copied.svg") {
			t.Fatalf("wrong demo icons in %s", lang)
		}
		if strings.Contains(string(html), "<form") || strings.Contains(string(html), `src="/`) {
			t.Fatalf("unexpected service markup in %s", lang)
		}
		re := regexp.MustCompile(`["'](\.\.?/[^"'#?]+)`)
		for _, m := range re.FindAllStringSubmatch(string(html)+string(js), -1) {
			if _, err := os.Stat(filepath.Join(out, dir, m[1])); err != nil {
				t.Errorf("%s link %q: %v", lang, m[1], err)
			}
		}
	}
}

func TestFAQTranslationAcrossCheckouts(t *testing.T) {
	en, err := englishReplacer()
	if err != nil {
		t.Fatal(err)
	}
	for _, newline := range []string{"\n", "\r\n"} {
		sentence := "工作台显示本次发布已核验后，读者就能从 KinPin" + newline +
			"                的在线节点读取文章和站内图片。外链图片仍由原网站提供。每次发布后，请让源节点保持在线，直到核验完成。"
		if got := en.Replace(normalizeNewlines(sentence)); !strings.HasPrefix(got, "Yes, once KinPin") || untranslated.MatchString(got) {
			t.Fatalf("missing translation with %q", newline)
		}
	}
}
