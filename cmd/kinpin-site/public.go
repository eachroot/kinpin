// Static product pages share the service's public template and demo behavior.
// All language-specific additions stay outside the running console.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed en.json
var translations []byte

//go:embed public.css
var publicStyles []byte

//go:embed favicon.ico
var favicon []byte

func normalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func englishReplacer() (*strings.Replacer, error) {
	var entries map[string]string
	if err := json.Unmarshal(translations, &entries); err != nil {
		return nil, err
	}
	// Longer phrases take precedence over the names within them.
	keys := make([]string, 0, len(entries))
	for k := range entries {
		if k == "" || entries[k] == "" {
			return nil, fmt.Errorf("empty translation for %q", k)
		}
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) == len(keys[j]) {
			return keys[i] < keys[j]
		}
		return len(keys[i]) > len(keys[j])
	})
	pairs := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		pairs = append(pairs, k, entries[k])
	}
	return strings.NewReplacer(pairs...), nil
}

const site = "https://kinpin.eachroot.org/"
const hreflang = `<link rel="alternate" hreflang="en" href="` + site + `" />
    <link rel="alternate" hreflang="zh-CN" href="` + site + `zh/" />
    <link rel="alternate" hreflang="x-default" href="` + site + `" />`

var untranslated = regexp.MustCompile("[\\p{Han}，。！？、]")

func writePages(src fs.FS, out, html string) error {
	if err := os.WriteFile(filepath.Join(out, "favicon.ico"), favicon, 0644); err != nil {
		return err
	}
	for _, name := range []string{"sitemap.xml", "robots.txt", "share.png"} {
		data, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, name), data, 0644); err != nil {
			return err
		}
	}
	en, err := englishReplacer()
	if err != nil {
		return err
	}
	css, err := fs.ReadFile(src, "home.css")
	if err != nil {
		return err
	}
	style := strings.ReplaceAll(string(css), "'/assets/", "'./assets/") + "\n" + string(publicStyles)
	if err := os.WriteFile(filepath.Join(out, "home.css"), []byte(style), 0644); err != nil {
		return err
	}
	script, err := fs.ReadFile(src, "home.js")
	if err != nil {
		return err
	}

	for _, language := range []string{"en", "zh-CN"} {
		dir, assets, suffix := out, "./", ""
		page, js := normalizeNewlines(html), normalizeNewlines(string(script))
		lang := `<a class="site-language" href="./zh/" hreflang="zh-CN" lang="zh-CN">中文</a>`
		if language == "zh-CN" {
			dir, assets, suffix = filepath.Join(out, "zh"), "../", "zh/"
			lang = `<a class="site-language" href="../" hreflang="en" lang="en">English</a>`
			if err := os.MkdirAll(dir, 0755); err != nil {
				return err
			}
			page = strings.ReplaceAll(page, "./assets/", "../assets/")
			page = strings.ReplaceAll(page, "登录后可自助登记站点。", "使用 Google、GitHub 或钱包登录后可登记站点。")
			page = strings.ReplaceAll(page, "钱包签名完成登录", "支持账号登录或钱包签名")
		} else {
			page = en.Replace(strings.Replace(page, `lang="zh-CN"`, `lang="en"`, 1))
			js = en.Replace(strings.ReplaceAll(js, "'zh-CN'", "'en'"))
			if match := untranslated.FindString(page + js); match != "" {
				return fmt.Errorf("untranslated text on public English site near %q", match)
			}
		}
		cardTitle := "KinPin · IPFS site pinning"
		if language == "zh-CN" {
			cardTitle = "KinPin（邻存） · IPFS 站点固定"
			page = strings.Replace(page, "<title>KinPin ·", "<title>KinPin（邻存） ·", 1)
		}
		card := `<meta property="og:title" content="` + cardTitle + `" />
    <meta property="og:image" content="` + site + `share.png" />
    <meta property="og:type" content="website" />
    <meta property="og:url" content="` + site + suffix + `" />`
		page = strings.Replace(page, "</title>", "</title>\n    "+card, 1)
		page = strings.Replace(page, "</title>", "</title>\n    "+hreflang+"\n    "+`<link rel="canonical" href="`+site+suffix+`" />`, 1)
		// Keep the SVG last so browsers that support both icons prefer it.
		page = strings.Replace(page, `<link rel="icon" `,
			`<link rel="icon" type="image/x-icon" sizes="16x16 32x32 48x48 64x64" href="`+assets+`favicon.ico" />`+"\n    "+
				`<link rel="icon" type="image/svg+xml" sizes="any" `, 1)
		page = strings.Replace(page, `href="./home.css"`, `href="`+assets+`home.css"`, 1)
		for _, group := range []string{"landing-desktop-account", "landing-mobile-controls"} {
			tag := `<div class="` + group + `">`
			page = strings.Replace(page, tag, tag+"\n            "+lang, 1)
		}
		const onboarding = `<li><a href="#workflow">`
		guideLabel := "Connect a site to KinPin"
		if language == "zh-CN" {
			guideLabel = "站点托管指南"
		}
		guide := fmt.Sprintf(`<li><a href="https://docs.eachroot.org/%skinpin/connect.html">%s</a></li>`, suffix, guideLabel)
		page = strings.Replace(page, onboarding, guide+"\n                "+onboarding, 1)
		const gateway = `<li><a href="https://ethna.me">`
		var ecosystem strings.Builder
		for _, name := range []string{"EachRoot", "KinPage", "KinTalk", "KinLink"} {
			host := strings.ToLower(name) + ".eachroot.org"
			if name == "EachRoot" {
				host = "eachroot.org"
			}
			fmt.Fprintf(&ecosystem, `<li><a href="https://%s/%s">%s</a></li>`+"\n                ", host, suffix, name)
		}
		page = strings.Replace(page, gateway, ecosystem.String()+gateway, 1)
		js = strings.ReplaceAll(js, "'/assets/", "'"+assets+"assets/") + "\n" + languageLinks
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(page), 0644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "home.js"), []byte(js), 0644); err != nil {
			return err
		}
	}
	return nil
}

const languageLinks = `
function syncLanguageLinks() {
  const section = location.hash.slice(1);
  document.querySelectorAll('.site-language').forEach(link => {
    link.hash = section && document.getElementById(section) ? section : '';
  });
}
window.addEventListener('hashchange', syncLanguageLinks);
syncLanguageLinks();
`
