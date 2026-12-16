package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestSwarmProxyOnlyUpgradesTheKinpinRoot(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "websocket" || r.Header.Get("Connection") != "Upgrade" || r.URL.Path != "/" {
			t.Error("Kubo did not receive the root WebSocket upgrade")
		}
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("X-Kinpin-Session") != "" {
			t.Error("Kinpin credentials were forwarded to the swarm listener")
		}
		w.WriteHeader(http.StatusTeapot)
	}))
	defer upstream.Close()
	target, _ := url.Parse(upstream.URL)
	base, _ := url.Parse("https://pin.example")
	s := &hostingHandler{cfg: config{baseURL: base}, admin: http.NewServeMux(), swarmProxy: newSwarmProxy(target, upstream.Client().Transport)}
	s.admin.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	for _, tc := range []struct {
		url     string
		upgrade bool
		want    int
	}{
		{"https://pin.example/", true, http.StatusTeapot},
		{"https://pin.example/", false, http.StatusOK},
		{"https://pin.example/healthz", true, http.StatusNotFound},
		{"https://elsewhere.example/", true, http.StatusNotFound},
	} {
		r := httptest.NewRequest(http.MethodGet, tc.url, nil)
		if tc.upgrade {
			r.Header.Set("Connection", "Upgrade")
			r.Header.Set("Upgrade", "websocket")
			r.Header.Set("Authorization", "Bearer example")
			r.Header.Set("Cookie", "session=example")
			r.Header.Set("X-Kinpin-Session", "example")
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("GET %s (upgrade %t) = %d, want %d", tc.url, tc.upgrade, w.Code, tc.want)
		}
	}
}

func TestDedicatedSwarmHost(t *testing.T) {
	base, _ := url.Parse("https://kinpin.eachroot.com")
	setup := config{baseURL: base, publicHostSuffix: "--pin.ethna.me", swarmHost: "peer.example.org", swarmWebSocket: true, ensGatewayDomain: "ethna.me"}
	if err := setup.validateSwarmHost(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"kinpin.eachroot.com", "ethna.me", "blog--pin.ethna.me", "Pin.ethna.me", "192.0.2.1", "pin.example:443", "https://pin.example", "example..com"} {
		cfg := setup
		cfg.swarmHost = bad
		if cfg.validateSwarmHost() == nil {
			t.Errorf("accepted invalid peer endpoint %q", bad)
		}
	}
	disabled := setup
	disabled.swarmWebSocket = false
	if disabled.validateSwarmHost() == nil {
		t.Fatal("accepted a peer endpoint without WebSocket support")
	}
	s := &hostingHandler{cfg: setup, admin: http.NewServeMux(), swarmProxy: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusSwitchingProtocols) })}
	s.admin.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	for _, tc := range []struct {
		host, path string
		upgrade    bool
		want       int
	}{
		{"kinpin.eachroot.com", "/", false, 200},
		{"kinpin.eachroot.com", "/", true, 404},
		{"kinpin.eachroot.com", "/console", false, 200},
		{"peer.example.org", "/", true, 101},
		{"peer.example.org", "/", false, 404},
		{"peer.example.org:443", "/console", false, 404},
		{"peer.example.org", "/api/v1/auth/session", false, 404},
		{"peer.example.org", "/auth/social/google/callback", false, 404},
		{"peer.example.org", "/api/v1/sites", true, 404},
	} {
		r := httptest.NewRequest(http.MethodGet, "https://"+tc.host+tc.path, nil)
		if tc.upgrade {
			r.Header.Set("Connection", "Upgrade")
			r.Header.Set("Upgrade", "websocket")
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s%s (upgrade %t): got %d, want %d", tc.host, tc.path, tc.upgrade, w.Code, tc.want)
		}
	}
}
