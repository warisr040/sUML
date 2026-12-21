package main

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func testPage(t *testing.T) []byte {
	b, err := os.ReadFile("web_index.html")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestOnlyRootPageForOwnHost(t *testing.T) {
	page := testPage(t)
	h := pageHandler(page, func() string { return "127.0.0.1:47391" })
	cases := []struct {
		method, host, path string
		want               int
	}{
		{"GET", "127.0.0.1:47391", "/", 200},
		{"HEAD", "127.0.0.1:47391", "/", 200},
		{"GET", "evil.example:47391", "/", 403}, // DNS rebinding
		{"GET", "localhost:47391", "/", 403},
		{"GET", "127.0.0.1:47391", "/../../Windows/win.ini", 404},
		{"GET", "127.0.0.1:47391", "/sUML.config.json", 404},
		{"GET", "127.0.0.1:47391", "/favicon.ico", 404},
		{"POST", "127.0.0.1:47391", "/", 405},
		{"PUT", "127.0.0.1:47391", "/", 405},
		{"DELETE", "127.0.0.1:47391", "/", 405},
		{"OPTIONS", "127.0.0.1:47391", "/", 405},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, "http://"+c.host+c.path, nil)
		r.Host = c.host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s %s: got %d, want %d", c.method, c.host, c.path, w.Code, c.want)
		}
		if w.Code == 200 && c.method == "GET" && w.Body.Len() != len(page) {
			t.Errorf("page not served whole")
		}
		if w.Code != 200 && strings.Contains(w.Body.String(), "<script") {
			t.Errorf("%s %s: error reply contains page content", c.method, c.path)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("X-Frame-Options") != "DENY" {
			t.Errorf("%s %s: security headers missing", c.method, c.path)
		}
	}
}

func TestCSPAllowsOnlyThePageScript(t *testing.T) {
	page := testPage(t)
	csp := pageCSP(page)
	m := scriptRe.FindAllSubmatch(page, -1)
	if len(m) != 1 {
		t.Fatalf("expected exactly one inline script, found %d", len(m))
	}
	sum := sha256.Sum256(m[0][1])
	want := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	if !strings.Contains(csp, "script-src "+want+";") {
		t.Errorf("CSP does not pin the page script: %s", csp)
	}
	for _, bad := range []string{"unsafe-inline' ;", "script-src 'self'", "unsafe-eval", "*"} {
		if strings.Contains(csp, bad) {
			t.Errorf("CSP contains %q: %s", bad, csp)
		}
	}
	for _, need := range []string{"connect-src 'none'", "frame-ancestors 'none'", "object-src 'none'", "base-uri 'none'", "form-action 'none'"} {
		if !strings.Contains(csp, need) {
			t.Errorf("CSP lacks %q", need)
		}
	}
}

func TestConfigLimits(t *testing.T) {
	if validConfig(`{"ui":{"theme":"basic"}}`) != "" {
		t.Error("valid settings rejected")
	}
	if validConfig("not json <script>") == "" {
		t.Error("invalid JSON accepted")
	}
	if validConfig(strings.Repeat("x", maxConfigBytes+1)) == "" {
		t.Error("oversized settings accepted")
	}
}

func TestServerTimeouts(t *testing.T) {
	s := newServer([]byte("x"), func() string { return "127.0.0.1:1" })
	if s.ReadHeaderTimeout == 0 || s.IdleTimeout == 0 || s.MaxHeaderBytes == 0 {
		t.Error("server has no timeouts / header limit")
	}
	_ = http.StatusOK
}
