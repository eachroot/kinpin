package main

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// A second, explicit HTTPS origin allows existing clients to keep their stored
// server during a migration. Never derive the trusted origin from request headers.
func (cfg config) managementOrigin() (*url.URL, error) {
	const key = "KINPIN_MANAGEMENT_ORIGIN"
	if os.Getenv(key) == "" {
		return nil, nil
	}
	u, err := originEnv(key, "")
	if err != nil {
		return nil, err
	}
	h := u.Hostname()
	if u.Scheme != "https" || u.Host != h || cfg.baseURL.Scheme != "https" || cfg.baseURL.Port() != "" ||
		!strings.Contains(h, ".") || len(h) > 253 || net.ParseIP(h) != nil ||
		h == cfg.baseURL.Hostname() || h == cfg.ensGatewayDomain || h == cfg.swarmHost ||
		strings.HasSuffix(h, cfg.hostedSuffix()) || (cfg.telegramWebhook != nil && h == cfg.telegramWebhook.Hostname()) {
		return nil, errors.New(key + " requires a distinct HTTPS host, using default HTTPS ports on both origins")
	}
	for _, label := range strings.Split(h, ".") {
		if !labelPattern.MatchString(label) {
			return nil, errors.New(key + " requires a lowercase DNS host")
		}
	}
	return u, nil
}

// Both origins share one store, lifecycle lock, bot, delivery loop and login
// throttle. Browser sessions, auth flows, signed messages and CSRF checks stay
// local to the origin at which the user signed in.
func (s *hostingHandler) withManagementOrigin(origin *url.URL, transport http.RoundTripper) http.Handler {
	if origin == nil {
		return s
	}
	cfg := s.cfg
	cfg.publicHostSuffix = s.cfg.hostedSuffix()
	cfg.baseURL = origin
	cfg.brand = s.brand
	cfg.socialFile = "" // The primary loaded the provider settings once.
	cfg.socialProviders = s.social.creds
	other := newHandler(cfg, s.store, s.tracker, transport)
	other.siteLifecycle = s.siteLifecycle
	other.adminAuth.adminThrottle = s.adminAuth.adminThrottle
	other.telegram = s.telegram
	other.swarmPeerID = s.swarmPeerID
	other.social.mu = s.social.mu
	other.social.file = s.social.file
	other.social.overrides = s.social.overrides
	other.social.peer = s.social
	s.social.peer = other.social

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.EqualFold(r.Host, origin.Host) || strings.EqualFold(r.Host, origin.Host+":443") {
			other.ServeHTTP(w, r)
			return
		}
		s.ServeHTTP(w, r)
	})
}
