package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

const newOrigin = "https://kinpin.eachroot.com"

func TestManagementOriginValidation(t *testing.T) {
	old, _ := url.Parse("https://pin.ethna.me")
	cfg := config{baseURL: old, publicHostSuffix: "--pin.ethna.me", ensGatewayDomain: "ethna.me", swarmHost: "swarm.example.com"}
	for _, v := range []string{"http://localhost", "https://pin.ethna.me", "https://example--pin.ethna.me", "https://ethna.me", "https://swarm.example.com", "https://kinpin.eachroot.com:8443", "https://127.0.0.1", "https://user@example.org", "https://bad.example/a", "https://foo..example", "https://example.org?next=a"} {
		t.Setenv("KINPIN_MANAGEMENT_ORIGIN", v)
		if _, err := cfg.managementOrigin(); err == nil {
			t.Errorf("allowed %q", v)
		}
	}
	t.Setenv("KINPIN_MANAGEMENT_ORIGIN", "")
	if u, err := cfg.managementOrigin(); u != nil || err != nil {
		t.Fatal("unexpected default")
	}
	t.Setenv("KINPIN_MANAGEMENT_ORIGIN", newOrigin)
	if u, err := cfg.managementOrigin(); err != nil || u.String() != newOrigin {
		t.Fatal("valid management origin refused")
	}
}

func TestManagementOriginIsolation(t *testing.T) {
	h := newAdminTestHandler(t, "synthetic-password", filepath.Join(t.TempDir(), "test.json"))
	u, _ := url.Parse(newOrigin)
	mux := h.withManagementOrigin(u, nil)
	do := func(method, base, path, origin, body string, cookie *http.Cookie, admin bool, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, base+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		if admin {
			r.Header.Set("Authorization", "Bearer "+socialTestAdmin)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s%s returned %d, expected %d", method, base, path, w.Code, want)
		}
		return w
	}
	login := "/api/v1/admin/login"
	credentials := `{"username":"ops-admin","password":"synthetic-password"}`
	do("POST", newOrigin, login, socialTestOrigin, credentials, nil, false, 403)
	a := do("POST", newOrigin, login, newOrigin, credentials, nil, false, 200)
	cookie := socialTestCookie(t, a, "admin-session")
	if !cookie.Secure || !cookie.HttpOnly || cookie.Domain != "" {
		t.Fatal("session must be bound to one host")
	}
	do("GET", newOrigin, "/api/v1/sites", newOrigin, "", cookie, false, 200)
	do("GET", socialTestOrigin, "/api/v1/sites", socialTestOrigin, "", cookie, false, 401)
	do("GET", newOrigin, "/api/v1/sites", newOrigin, "", nil, true, 200)
	do("GET", socialTestOrigin, "/api/v1/sites", socialTestOrigin, "", nil, true, 200)
	do("GET", "https://other.example", "/healthz", newOrigin, "", nil, false, 404)
	settings := "/api/v1/admin/social"
	do("PUT", newOrigin, settings, newOrigin, `{"providers":{"google":{"clientId":"example","clientSecret":"dummy"},"github":{"clientId":"example2","clientSecret":"dummy2"}}}`, nil, true, 200)
	for _, base := range []string{newOrigin, socialTestOrigin} {
		for _, p := range []string{"google", "github"} {
			start := "/auth/social/" + p
			w := do("GET", base, start+"/start", base, "", nil, false, 303)
			redirect, err := url.Parse(w.Header().Get("Location"))
			if err != nil || redirect.Query().Get("redirect_uri") != base+start+"/callback" {
				t.Fatal("incorrect callback")
			}
		}
	}
	do("PUT", socialTestOrigin, settings, socialTestOrigin, `{"providers":{"google":{"clear":true}}}`, nil, true, 200)
	do("GET", newOrigin, "/auth/social/google/start", newOrigin, "", nil, false, 404)
	wallet := "/api/v1/sites/wallet/challenge"
	payload := `{"address":"0x7e5f4552091a69125d5dfcb7b8c2659029395bdf","chainId":"1"}`
	do("POST", newOrigin, wallet, socialTestOrigin, payload, nil, false, 403)
	w := do("POST", newOrigin, wallet, newOrigin, payload, nil, false, 200)
	var challenge map[string]string
	if json.Unmarshal(w.Body.Bytes(), &challenge) != nil || !strings.HasPrefix(challenge["message"], newOrigin+" wants") {
		t.Fatal("unexpected wallet origin")
	}
	for i := 0; i < adminMaxFailures; i++ {
		do("POST", newOrigin, login, newOrigin, `{"username":"ops-admin","password":"invalid"}`, nil, false, 401)
	}
	do("POST", socialTestOrigin, login, socialTestOrigin, credentials, nil, false, 429)
}
