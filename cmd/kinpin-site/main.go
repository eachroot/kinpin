// Command kinpin-site renders the public product page from the service's existing template.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const service = "https://kinpin.eachroot.com"

func main() {
	out := flag.String("out", "", "empty destination directory")
	flag.Parse()
	if *out == "" {
		log.Fatal("specify -out when running from the repository root")
	}
	if err := build(os.DirFS("settings"), *out); err != nil {
		log.Fatal(err)
	}
}

func build(src fs.FS, out string) error {
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("output directory must be empty: %s", out)
	}

	page, err := template.New("home.html").Option("missingkey=error").ParseFS(src, "home.html", "brand.html")
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := page.Execute(&buf, map[string]any{
		"Name": "KinPin", "GatewayDomain": "ethna.me", "ThemeColor": "#f7f6f1",
		"IconURL": "/assets/kinpin.svg", "LogoURL": "", "CustomColor": false,
	}); err != nil {
		return err
	}

	// Keep the static files usable both at the custom domain and under /kinpin/.
	// Interactive links must always leave the public site for the live service.
	html := strings.NewReplacer(
		`href="/"`, `href="./"`,
		`href="/activate"`, `href="`+service+`/activate"`,
		`href="/console"`, `href="`+service+`/console"`,
		`href="/settings"`, `href="`+service+`/settings"`,
		`href="/healthz"`, `href="`+service+`/healthz"`,
		`href="/home.css"`, `href="./home.css"`,
		`src="/home.js"`, `src="./home.js"`,
		`"/assets/`, `"./assets/`,
		"Kinpage", "KinPage",
		"</title>", "</title>\n    "+`<link rel="canonical" href="https://kinpin.eachroot.org/" />`,
	).Replace(buf.String())
	if err := os.WriteFile(filepath.Join(out, "index.html"), []byte(html), 0644); err != nil {
		return err
	}
	for _, name := range []string{"home.css", "home.js"} {
		content, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		content = bytes.ReplaceAll(content, []byte("'/assets/"), []byte("'./assets/"))
		if err := os.WriteFile(filepath.Join(out, name), content, 0644); err != nil {
			return err
		}
	}
	assets, err := fs.Sub(src, "assets")
	if err != nil {
		return err
	}
	return os.CopyFS(filepath.Join(out, "assets"), assets)
}
