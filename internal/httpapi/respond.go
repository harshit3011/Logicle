package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/harshit3011/logicle/internal/daily"
)

const maxBodyBytes = 16 << 10

// Error codes. Every error response has the shape
//
//	{"error": {"code": "...", "message": "...", "fields": {...}?, "details": {...}?}}
const (
	codeBadRequest     = "bad_request"
	codeInvalidJSON    = "invalid_json"
	codeValidation     = "validation_failed"
	codeNotFound       = "not_found"
	codeNotLaunched    = "not_launched"
	codeWrongFormat    = "wrong_format"
	codeAlreadyPlayed  = "already_played"
	codeRateLimited    = "rate_limited"
	codeUnsupportedMT  = "unsupported_media_type"
	codeMethod         = "method_not_allowed"
	codeNoChallenges   = "no_challenges"
	codeInternal       = "internal"
	cacheNoStore       = "no-store"
	headerCacheControl = "Cache-Control"
)

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
	Details map[string]any    `json:"details,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // URLs like playUrl keep a literal "&"; responses are never inlined into HTML
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeErrorBody(w, status, errorBody{Code: code, Message: msg})
}

func writeErrorBody(w http.ResponseWriter, status int, b errorBody) {
	w.Header().Set(headerCacheControl, cacheNoStore)
	writeJSON(w, status, map[string]errorBody{"error": b})
}

func writeFieldErrors(w http.ResponseWriter, fields map[string]string) {
	writeErrorBody(w, http.StatusUnprocessableEntity, errorBody{
		Code: codeValidation, Message: "request failed validation", Fields: fields,
	})
}

// decodeJSON reads a single JSON object into dst, rejecting unknown fields, oversized bodies,
// trailing data and non-JSON content types. An empty body is allowed when allowEmpty is set.
// It writes the error response itself and returns false on failure.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, allowEmpty bool) bool {
	if ct := r.Header.Get("Content-Type"); ct != "" {
		mt, _, err := mime.ParseMediaType(ct)
		if err != nil || mt != "application/json" {
			writeError(w, http.StatusUnsupportedMediaType, codeUnsupportedMT, "Content-Type must be application/json")
			return false
		}
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) && allowEmpty {
			return true
		}
		var maxErr *http.MaxBytesError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.As(err, &maxErr):
			writeError(w, http.StatusRequestEntityTooLarge, codeBadRequest, fmt.Sprintf("body must be at most %d bytes", maxBodyBytes))
		case errors.As(err, &typeErr):
			writeFieldErrors(w, map[string]string{typeErr.Field: "must be a " + typeErr.Type.String()})
		case errors.Is(err, io.EOF):
			writeError(w, http.StatusBadRequest, codeInvalidJSON, "request body is required")
		default:
			msg := strings.TrimPrefix(err.Error(), "json: ")
			writeError(w, http.StatusBadRequest, codeInvalidJSON, "invalid JSON: "+msg)
		}
		return false
	}
	if dec.More() {
		writeError(w, http.StatusBadRequest, codeInvalidJSON, "body must contain a single JSON object")
		return false
	}
	return true
}

// publicCache sets a CDN-friendly Cache-Control: browsers keep it for maxAge, shared caches for sMaxAge.
func publicCache(w http.ResponseWriter, maxAge, sMaxAge time.Duration) {
	w.Header().Set(headerCacheControl, fmt.Sprintf("public, max-age=%d, s-maxage=%d",
		int(maxAge.Seconds()), int(sMaxAge.Seconds())))
}

// dayCache is publicCache for responses that change at the daily reset (/api/daily,
// /api/today). Every lifetime is capped so no cache, browser or CDN, can serve the response
// past 00:00 UTC: max-age and s-maxage are capped at the time left, and stale-while-revalidate
// gets only what's left after s-maxage (s-maxage + swr ≤ time left; omitted when nothing is).
func dayCache(w http.ResponseWriter, now time.Time, maxAge, sMaxAge, swr time.Duration) {
	left := daily.NextReset(now).Sub(now).Truncate(time.Second)
	maxAge, sMaxAge = min(maxAge, left), min(sMaxAge, left)
	cc := fmt.Sprintf("public, max-age=%d, s-maxage=%d", int(maxAge.Seconds()), int(sMaxAge.Seconds()))
	if swr = min(swr, left-sMaxAge); swr >= time.Second {
		cc += fmt.Sprintf(", stale-while-revalidate=%d", int(swr.Seconds()))
	}
	w.Header().Set(headerCacheControl, cc)
}

// writeJSONETag writes v (status 200) with a weak ETag computed from etagOf, and answers a
// matching If-None-Match with 304. etagOf is v minus fields that change on every request but
// don't change the meaning (server_time), so revalidation can actually hit.
func writeJSONETag(w http.ResponseWriter, r *http.Request, v, etagOf any) {
	src, err := json.Marshal(etagOf)
	if err != nil {
		writeJSON(w, http.StatusOK, v)
		return
	}
	sum := sha256.Sum256(src)
	etag := `W/"` + hex.EncodeToString(sum[:12]) + `"`
	w.Header().Set("ETag", etag)
	if etagMatch(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// etagMatch implements the weak comparison If-None-Match uses.
func etagMatch(header, etag string) bool {
	weak := strings.TrimPrefix(etag, "W/")
	for c := range strings.SplitSeq(header, ",") {
		c = strings.TrimSpace(c)
		if c == "*" || strings.TrimPrefix(c, "W/") == weak {
			return true
		}
	}
	return false
}

// ttlCache is a tiny expiring map for hot, small datasets (topics, challenges, today's pick,
// stats summaries). Entries are bounded by the number of distinct valid keys.
type ttlCache[K comparable, V any] struct {
	mu  sync.Mutex
	ttl time.Duration
	m   map[K]ttlEntry[V]
}

type ttlEntry[V any] struct {
	v   V
	exp time.Time
}

func newTTL[K comparable, V any](ttl time.Duration) *ttlCache[K, V] {
	return &ttlCache[K, V]{ttl: ttl, m: map[K]ttlEntry[V]{}}
}

func (c *ttlCache[K, V]) get(k K, now time.Time) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok || now.After(e.exp) {
		var zero V
		return zero, false
	}
	return e.v, true
}

func (c *ttlCache[K, V]) set(k K, v V, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) > 10_000 { // defensive: never grow without bound
		clear(c.m)
	}
	c.m[k] = ttlEntry[V]{v: v, exp: now.Add(c.ttl)}
}

// load returns the cached value or calls fn and caches its result (errors are not cached).
func (c *ttlCache[K, V]) load(k K, now time.Time, fn func() (V, error)) (V, error) {
	if v, ok := c.get(k, now); ok {
		return v, nil
	}
	v, err := fn()
	if err != nil {
		return v, err
	}
	c.set(k, v, now)
	return v, nil
}
