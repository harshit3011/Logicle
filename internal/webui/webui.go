// Package webui serves the built React app (web/ → internal/webui/dist) from the Go binary.
//
// The dist folder is embedded only in builds tagged `embedweb` (the Dockerfile does this), so
// `go test ./...` and `go run` work without building the frontend; in local dev Vite serves it.
package webui

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"html"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

// Cache policies.
const (
	cacheImmutable = "public, max-age=31536000, immutable" // /assets/*: file names carry a content hash
	cacheShort     = "public, max-age=3600"                // other public files (favicon, …)
	cacheHTML      = "no-cache"                            // index.html: always revalidate to pick up new hashes
)

// Handler serves dist with an index.html fallback for client-side routes.
type Handler struct {
	dist    fs.FS
	index   []byte
	scripts []string // CSP sources ('sha256-…') for index.html's inline scripts
}

// New prepares dist for serving. index.html's %SITE_URL% placeholders (canonical link, og:url,
// og:image) are filled from siteURL once, here, so one image works for any domain.
func New(dist fs.FS, siteURL string) (*Handler, error) {
	raw, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return nil, errors.New("webui: dist has no index.html (build the frontend with `npm run build` in web/)")
	}
	index := bytes.ReplaceAll(raw, []byte("%SITE_URL%"), []byte(html.EscapeString(strings.TrimRight(siteURL, "/"))))
	return &Handler{dist: dist, index: index, scripts: inlineScriptHashes(index)}, nil
}

var inlineScript = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// inlineScriptHashes returns a CSP hash source for each inline <script> (the pre-paint theme
// script), so the CSP can allow exactly those without 'unsafe-inline'.
func inlineScriptHashes(index []byte) []string {
	var out []string
	for _, m := range inlineScript.FindAllSubmatch(index, -1) {
		sum := sha256.Sum256(m[1])
		out = append(out, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	return out
}

// CSP is the Content-Security-Policy for the app. Everything is same-origin: scripts, styles,
// fonts (bundled) and API calls.
func (h *Handler) CSP() string {
	return CSP(h.scripts)
}

// CSP builds the policy with the given extra script sources. Exported so the API can send the
// same policy when no frontend is embedded.
func CSP(scriptSources []string) string {
	script := strings.TrimSpace("'self' " + strings.Join(scriptSources, " "))
	return strings.Join([]string{
		"default-src 'self'",
		"script-src " + script,
		"style-src 'self' 'unsafe-inline'", // React style props and library-injected styles
		"img-src 'self' data:",
		"font-src 'self' data:", // Vite inlines tiny font subsets as data: URLs
		"connect-src 'self'",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; ")
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || name == "index.html" {
		h.serveIndex(w, r)
		return
	}
	if f, err := fs.Stat(h.dist, name); err == nil && !f.IsDir() {
		h.serveFile(w, r, name)
		return
	}
	// A missing hashed asset or any other file-looking path is a real 404: answering with
	// index.html would get HTML cached as JavaScript (forever, under /assets/).
	if strings.HasPrefix(name, "assets/") || path.Ext(name) != "" {
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}
	h.serveIndex(w, r) // client-side route: /practice, /profile, …
}

func (h *Handler) serveIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", cacheHTML)
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(h.index))
}

func (h *Handler) serveFile(w http.ResponseWriter, r *http.Request, name string) {
	b, err := fs.ReadFile(h.dist, name)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", cacheImmutable)
	} else {
		w.Header().Set("Cache-Control", cacheShort)
	}
	if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(b))
}
