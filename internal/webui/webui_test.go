package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

const indexHTML = `<!doctype html><html><head><script>
      document.documentElement.dataset.theme = "light";
    </script><link rel="canonical" href="%SITE_URL%/"><meta property="og:image" content="%SITE_URL%/og/daily.png"></head>
<body><div id="root"></div><script type="module" src="/assets/index-abc123.js"></script></body></html>`

func handler(t *testing.T) *Handler {
	t.Helper()
	h, err := New(fstest.MapFS{
		"index.html":             {Data: []byte(indexHTML)},
		"favicon.svg":            {Data: []byte("<svg/>")},
		"assets/index-abc123.js": {Data: []byte("console.log(1)")},
	}, "https://logicle.example.com/")
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestServesIndexWithSiteURL(t *testing.T) {
	h := handler(t)
	for _, p := range []string{"/", "/index.html", "/practice", "/profile?x=1", "/deep/client/route"} {
		rec := get(h, p)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `<div id="root">`) {
			t.Fatalf("%s: %d, want the SPA index", p, rec.Code)
		}
		if rec.Header().Get("Cache-Control") != cacheHTML {
			t.Errorf("%s: Cache-Control = %q", p, rec.Header().Get("Cache-Control"))
		}
		body := rec.Body.String()
		if strings.Contains(body, "%SITE_URL%") || !strings.Contains(body, `href="https://logicle.example.com/"`) ||
			!strings.Contains(body, `content="https://logicle.example.com/og/daily.png"`) {
			t.Fatalf("%s: placeholders not filled:\n%s", p, body)
		}
	}
}

func TestStaticCaching(t *testing.T) {
	h := handler(t)
	rec := get(h, "/assets/index-abc123.js")
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != cacheImmutable ||
		!strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("asset: %d %v", rec.Code, rec.Header())
	}
	if rec := get(h, "/favicon.svg"); rec.Header().Get("Cache-Control") != cacheShort {
		t.Fatalf("favicon Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
}

func TestMissingFilesAre404NotIndex(t *testing.T) {
	h := handler(t)
	for _, p := range []string{"/assets/index-old999.js", "/robots.txt", "/assets/nothing"} {
		rec := get(h, p)
		if rec.Code != 404 || strings.Contains(rec.Body.String(), "root") {
			t.Fatalf("%s: %d, want a plain 404", p, rec.Code)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: 404 must not be cached", p)
		}
	}
}

func TestOnlyGetAndHead(t *testing.T) {
	rec := httptest.NewRecorder()
	handler(t).ServeHTTP(rec, httptest.NewRequest("POST", "/", nil))
	if rec.Code != 405 {
		t.Fatalf("POST / = %d", rec.Code)
	}
}

func TestCSPAllowsExactlyTheInlineScript(t *testing.T) {
	csp := handler(t).CSP()
	if !strings.Contains(csp, "script-src 'self' 'sha256-") || strings.Contains(csp, "unsafe-inline' 'sha") ||
		!strings.Contains(csp, "frame-ancestors 'none'") || !strings.Contains(csp, "font-src 'self' data:") {
		t.Fatalf("CSP = %s", csp)
	}
	if strings.Count(csp, "sha256-") != 1 {
		t.Fatalf("want one inline script hash: %s", csp)
	}
}

func TestNewRequiresIndex(t *testing.T) {
	if _, err := New(fstest.MapFS{}, "https://x"); err == nil {
		t.Fatal("want an error without index.html")
	}
}
