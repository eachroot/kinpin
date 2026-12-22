package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestPublicLandingAndWorkbenchRoutes(t *testing.T) {
	base, _ := url.Parse("https://pin.example")
	gateway, _ := url.Parse("http://127.0.0.1:8080")
	handler := newHandler(config{baseURL: base, gatewayURL: gateway}, nil, nil, nil)
	get := func(path string, headers map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, base.String()+path, nil)
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}

	for _, path := range []string{"/", "/sites", "/sites/"} {
		res := get(path, nil)
		if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `href="/activate"`) ||
			!strings.Contains(res.Body.String(), `href="/console"`) {
			t.Errorf("%s should serve the landing page with same-origin entry points, got %d", path, res.Code)
		}
		if !strings.Contains(res.Body.String(), `<title>KinPin（邻存） · IPFS 站点固定</title>`) ||
			!strings.Contains(res.Body.String(), "EachRoot（森邻）") || !strings.Contains(res.Body.String(), "KinPage") {
			t.Errorf("%s should use the KinPin and KinPage names", path)
		}
		policy := res.Header().Get("Content-Security-Policy")
		for _, directive := range []string{"img-src 'self'", "font-src 'self'", "media-src 'self'"} {
			if !strings.Contains(policy, directive) {
				t.Errorf("%s does not allow %s", path, directive)
			}
		}
	}
	for _, path := range []string{"/activate", "/admin", "/console", "/console/sites", "/console/comments", "/console/access", "/settings"} {
		res := get(path, nil)
		body := res.Body.String()
		if res.Code != http.StatusOK || !strings.Contains(body, `src="/settings.js"`) {
			t.Errorf("%s should open the workbench shell, got %d", path, res.Code)
		}
		if !strings.Contains(body, `data-service-name="KinPin"`) {
			t.Errorf("%s should use the default KinPin brand", path)
		}
		if !strings.Contains(body, `id="login-panel" aria-labelledby="login-title" hidden`) ||
			!strings.Contains(body, `id="session-loading"`) {
			t.Errorf("%s should keep the login form hidden while the browser checks the session", path)
		}
	}

	for _, path := range []string{"/", "/console", "/settings.js"} {
		script := "script-src 'self'"
		connect := "connect-src 'self'"
		if path != "/settings.js" {
			script += " https://static.cloudflareinsights.com"
			connect += " https://cloudflareinsights.com"
		}
		policy := strings.Split(get(path, nil).Header().Get("Content-Security-Policy"), "; ")
		if !slices.Contains(policy, script) || !slices.Contains(policy, connect) {
			t.Errorf("%s served unexpected script or connection sources: %v", path, policy)
		}
	}

	res := get("/assets/landing/sites-loop.mp4", map[string]string{"Range": "bytes=0-15"})
	if res.Code != http.StatusPartialContent || res.Body.Len() != 16 || res.Header().Get("Content-Type") != "video/mp4" {
		t.Errorf("video range request returned %d, %d bytes, content type %q", res.Code, res.Body.Len(), res.Header().Get("Content-Type"))
	}
	for _, path := range []string{"/assets/", "/assets/icons/", "/assets/missing.webp", "/assets/%2e%2e/home.html"} {
		if res := get(path, nil); res.Code != http.StatusNotFound {
			t.Errorf("%s should not expose a directory or private file, got %d", path, res.Code)
		}
	}
	if res := get("/api/v1/sites", nil); res.Code != http.StatusUnauthorized {
		t.Errorf("site management API should require authentication, got %d", res.Code)
	}
}

func TestConsoleLocaleAndKinTalkScripts(t *testing.T) {
	base, _ := url.Parse("https://pin.example")
	gateway, _ := url.Parse("http://127.0.0.1:8080")
	handler := newHandler(config{baseURL: base, gatewayURL: gateway}, nil, nil, nil)
	for _, pref := range []struct{ header, cookie, language, login, emptyQueue, siteFilter string }{
		{"en-US,en;q=0.9", "", "en-US", "Sign in with Google", "Queue clear", "Focus"},
		{"zh-CN", "", "zh-CN", "使用 Google 登录", "暂无待审留言", "只看此站"},
		{"en-US", "zh", "zh-CN", "使用 Google 登录", "暂无待审留言", "只看此站"},
		{"zh", "en", "en-US", "Sign in with Google", "Queue clear", "Focus"},
	} {
		for _, path := range []string{"/activate", "/console", "/console/comments", "/settings", "/settings.js", "/console.js", "/comments-page.js", "/site.js"} {
			req := httptest.NewRequest("GET", base.String()+path, nil)
			req.Header.Set("Accept-Language", pref.header)
			if pref.cookie != "" {
				req.AddCookie(&http.Cookie{Name: "kinpin_lang", Value: pref.cookie})
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			body := res.Body.String()
			if res.Code != 200 || res.Header().Get("Content-Language") != pref.language || !strings.Contains(res.Header().Get("Cache-Control"), "no-store") {
				t.Fatalf("%s %s returned %d or invalid locale/cache policy", path, pref.language, res.Code)
			}
			if !strings.HasSuffix(path, ".js") && (!strings.Contains(body, pref.login) || !strings.Contains(body, "locale-switch")) {
				t.Fatalf("%s missing localized sign in", path)
			}
			if path == "/console" || path == "/console.js" {
				if !strings.Contains(body, pref.emptyQueue) || !strings.Contains(body, pref.siteFilter) {
					t.Errorf("%s missing localized overview labels for %s", path, pref.language)
				}
			}
			if strings.Contains(body, "/comments.js") && !strings.Contains(body, "https://cdn.eachroot.com/kintalk/v1/comments.js") || strings.Contains(body, "data-comment-toggle") || strings.Contains(body, "data-slug=") {
				t.Fatalf("%s emits retired code", path)
			}
			if path == "/comments-page.js" && !strings.Contains(body, "https://cdn.eachroot.com/kintalk/v1/comments.js") {
				t.Fatal("missing KinTalk snippet")
			}
		}
	}
}
