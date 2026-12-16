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

func TestManagementOriginIsolation(t *testing.T) {
	h := newAdminTestHandler(t, "synthetic-password", filepath.Join(t.TempDir(), "test.json"))
	const newOrigin = socialTestOrigin
	const otherOrigin = "https://pin.ethna.me"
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
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s%s returned %d, expected %d", method, base, path, w.Code, want)
		}
		return w
	}
	login := "/api/v1/admin/login"
	credentials := `{"username":"ops-admin","password":"synthetic-password"}`
	do("POST", newOrigin, login, otherOrigin, credentials, nil, false, 403)
	a := do("POST", newOrigin, login, newOrigin, credentials, nil, false, 200)
	cookie := socialTestCookie(t, a, "admin-session")
	if !cookie.Secure || !cookie.HttpOnly || cookie.Domain != "" {
		t.Fatal("session must be bound to one host")
	}
	do("GET", newOrigin, "/api/v1/sites", newOrigin, "", cookie, false, 200)
	do("GET", otherOrigin, "/api/v1/sites", otherOrigin, "", cookie, false, 404)
	do("GET", newOrigin, "/api/v1/sites", newOrigin, "", nil, true, 200)
	do("GET", otherOrigin, "/api/v1/sites", otherOrigin, "", nil, true, 404)
	do("GET", "https://other.example", "/healthz", newOrigin, "", nil, false, 404)
	settings := "/api/v1/admin/social"
	do("PUT", newOrigin, settings, newOrigin, `{"providers":{"google":{"clientId":"example","clientSecret":"dummy"},"github":{"clientId":"example2","clientSecret":"dummy2"}}}`, nil, true, 200)

	for _, p := range []string{"google", "github"} {
		start := "/auth/social/" + p
		w := do("GET", newOrigin, start+"/start", newOrigin, "", nil, false, 303)
		redirect, err := url.Parse(w.Header().Get("Location"))
		if err != nil || redirect.Query().Get("redirect_uri") != newOrigin+start+"/callback" {
			t.Fatal("incorrect callback")
		}
	}
	do("GET", otherOrigin, "/auth/social/google/start", otherOrigin, "", nil, false, 404)
	do("PUT", newOrigin, settings, newOrigin, `{"providers":{"google":{"clear":true}}}`, nil, true, 200)
	do("GET", newOrigin, "/auth/social/google/start", newOrigin, "", nil, false, 404)
	wallet := "/api/v1/sites/wallet/challenge"
	payload := `{"address":"0x7e5f4552091a69125d5dfcb7b8c2659029395bdf","chainId":"1"}`
	do("POST", newOrigin, wallet, otherOrigin, payload, nil, false, 403)
	w := do("POST", newOrigin, wallet, newOrigin, payload, nil, false, 200)
	var challenge map[string]string
	if json.Unmarshal(w.Body.Bytes(), &challenge) != nil || !strings.HasPrefix(challenge["message"], newOrigin+" wants") {
		t.Fatal("unexpected wallet origin")
	}
	for i := 0; i < adminMaxFailures; i++ {
		do("POST", newOrigin, login, newOrigin, `{"username":"ops-admin","password":"invalid"}`, nil, false, 401)
	}
	do("POST", newOrigin, login, newOrigin, credentials, nil, false, 429)
}
