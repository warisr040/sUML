// Local page server for the sUML window. It is deliberately tiny and strict:
//   - listens on the loopback interface only (127.0.0.1), never on the network;
//   - answers only GET/HEAD for "/" with the embedded page, nothing else (no files, no uploads, no API);
//   - rejects any request whose Host is not exactly 127.0.0.1:<port>, so a web page in another browser cannot
//     reach it through DNS rebinding;
//   - sends a Content-Security-Policy that allows only the page's own inline script (by its SHA-256 hash), so
//     injected markup or inline event handlers can never run, and that blocks every network request.
package main

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var scriptRe = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// pageCSP builds the policy from the page itself, so it always matches the script that is embedded.
func pageCSP(page []byte) string {
	var hashes []string
	for _, m := range scriptRe.FindAllSubmatch(page, -1) {
		sum := sha256.Sum256(m[1])
		hashes = append(hashes, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	return "default-src 'none'; script-src " + strings.Join(hashes, " ") + "; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; " +
		"connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
}

func pageHandler(page []byte, host func() string) http.Handler {
	csp := pageCSP(page)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		if r.Host != host() {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Content-Security-Policy", csp)
		if r.Method == http.MethodHead {
			return
		}
		w.Write(page)
	})
}

func newServer(page []byte, host func() string) *http.Server {
	return &http.Server{
		Handler:           pageHandler(page, host),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
}

// Settings file limits: the file only ever holds the app's own JSON settings.
const maxConfigBytes = 4 << 20

func validConfig(s string) string {
	if len(s) > maxConfigBytes {
		return "settings are too large"
	}
	if s != "" && !jsonValid(s) {
		return "settings are not valid JSON"
	}
	return ""
}
