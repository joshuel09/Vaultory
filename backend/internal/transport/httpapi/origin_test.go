package httpapi

import (
	"github.com/joshuel09/vaultory/backend/internal/identity"
	"github.com/joshuel09/vaultory/backend/internal/origin"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type observedBody struct{ reads int }

func (b *observedBody) Read([]byte) (int, error) { b.reads++; return 0, io.EOF }
func (*observedBody) Close() error               { return nil }
func TestOriginProtectionSignals(t *testing.T) {
	trusted, err := origin.ParseList("https://app.example")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name           string
		origins, sites []string
		allowed        bool
	}{
		{"origin", []string{"https://app.example"}, nil, true},
		{"canonical", []string{"HTTPS://APP.EXAMPLE:443"}, nil, true},
		{"metadata", nil, []string{"same-origin"}, true},
		{"both", []string{"https://app.example"}, []string{"same-origin"}, true},
		{"missing", nil, nil, false},
		{"empty", []string{""}, []string{"same-origin"}, false},
		{"null", []string{"null"}, []string{"same-origin"}, false},
		{"untrusted", []string{"https://private-source.example"}, []string{"same-origin"}, false},
		{"duplicate", []string{"https://app.example", "https://app.example"}, nil, false},
		{"list", []string{"https://app.example, https://app.example"}, nil, false},
		{"cross-site veto", []string{"https://app.example"}, []string{"cross-site"}, false},
		{"same-site veto", []string{"https://app.example"}, []string{"same-site"}, false},
		{"none veto", []string{"https://app.example"}, []string{"none"}, false},
		{"unknown metadata", []string{"https://app.example"}, []string{"future"}, true},
		{"unknown alone", nil, []string{"future"}, false},
		{"uppercase", nil, []string{"SAME-ORIGIN"}, false},
		{"quoted", nil, []string{`"same-origin"`}, false},
		{"repeated metadata", nil, []string{"same-origin", "same-origin"}, false},
		{"unusable with origin", []string{"https://app.example"}, []string{"same-origin", "cross-site"}, true},
		{"whitespace", nil, []string{"\tsame-origin "}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := &observedBody{}
			calls := 0
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; _, _ = io.ReadAll(r.Body); w.WriteHeader(204) })
			r := httptest.NewRequest("POST", "/api/collectibles", body)
			if c.origins != nil {
				r.Header["Origin"] = c.origins
			}
			if c.sites != nil {
				r.Header["Sec-Fetch-Site"] = c.sites
			}
			w := httptest.NewRecorder()
			originProtection(trusted, next).ServeHTTP(w, r)
			if c.allowed {
				if w.Code != 204 || calls != 1 {
					t.Fatalf("status=%d calls=%d", w.Code, calls)
				}
			} else {
				if w.Code != 403 || calls != 0 || body.reads != 0 {
					t.Fatalf("status=%d calls=%d reads=%d", w.Code, calls, body.reads)
				}
				if w.Header().Get("Cache-Control") != "no-store" || strings.TrimSpace(w.Body.String()) != `{"error":{"code":"invalid_origin","message":"This request could not be verified. Refresh the page and try again."}}` {
					t.Fatal("refusal envelope/cache policy changed")
				}
			}
			if w.Header().Get("Vary") != "Origin, Sec-Fetch-Site" {
				t.Fatal("missing source variance")
			}
		})
	}
}
func TestOriginProtectionBoundariesAndVary(t *testing.T) {
	trusted, _ := origin.ParseList("https://app.example")
	for _, c := range []struct {
		method, path string
		status       int
	}{{"GET", "/api/collectibles", 204}, {"HEAD", "/api/collectibles", 204}, {"OPTIONS", "/api/collectibles", 204}, {"POST", "/apix", 204}, {"POST", "/", 204}, {"PATCH", "/api", 403}, {"CUSTOM", "/api/unknown", 403}} {
		w := httptest.NewRecorder()
		originProtection(trusted, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })).ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != c.status {
			t.Errorf("%s %s: %d", c.method, c.path, w.Code)
		}
	}
	for _, vary := range []string{"Accept-Encoding", "origin", "*"} {
		w := httptest.NewRecorder()
		w.Header().Set("Vary", vary)
		originProtection(trusted, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(w, httptest.NewRequest("POST", "/api", nil))
		if !strings.Contains(strings.ToLower(w.Header().Get("Vary")), strings.ToLower(vary)) {
			t.Fatal("lost existing Vary")
		}
	}
	r := httptest.NewRequest("POST", "/api", nil)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	originProtection(origin.Set{}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("zero configuration granted trust") })).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("zero configuration did not refuse")
	}
	if _, err := NewServer(nil, nil, origin.Set{}); err == nil {
		t.Fatal("server accepted missing configuration")
	}
}

type countingResolver struct{ calls int }

func (r *countingResolver) Resolve(*http.Request) (identity.CollectorID, error) {
	r.calls++
	return identity.CollectorID{}, identity.ErrUnresolved
}
func TestEveryWriteProtectsBeforeSessionResolution(t *testing.T) {
	trusted, _ := origin.ParseList("https://app.example")
	for _, route := range []struct{ method, path string }{{"POST", "/api/collectibles"}, {"PUT", "/api/collectibles/id"}, {"DELETE", "/api/collectibles/id"}, {"POST", "/api/trash/id/restore"}, {"DELETE", "/api/trash/id"}, {"POST", "/api/images"}} {
		resolver := &countingResolver{}
		server, err := NewServer(nil, resolver, trusted)
		if err != nil {
			t.Fatal(err)
		}
		for _, accepted := range []bool{false, true} {
			r := httptest.NewRequest(route.method, route.path, strings.NewReader("invalid body"))
			if accepted {
				r.Header.Set("Origin", "https://app.example")
			}
			w := httptest.NewRecorder()
			server.Routes().ServeHTTP(w, r)
			expected := 403
			if accepted {
				expected = 401
			}
			if w.Code != expected {
				t.Fatalf("%s %s: %d", route.method, route.path, w.Code)
			}
			if !accepted && resolver.calls != 0 {
				t.Fatal("resolved session before refusal")
			}
			if accepted && resolver.calls != 1 {
				t.Fatal("accepted source bypassed session resolution")
			}
		}
	}
}

func TestForwardingHeadersNeverGrantSourceTrust(t *testing.T) {
	trusted, _ := origin.ParseList("https://app.example")
	r := httptest.NewRequest("POST", "https://app.example/api/collectibles", nil)
	r.Header.Set("Forwarded", "host=app.example;proto=https")
	r.Header.Set("X-Forwarded-Host", "app.example")
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("Referer", "https://app.example/")
	w := httptest.NewRecorder()
	originProtection(trusted, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("asserted host granted trust") })).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("source absence was rescued")
	}
	r.Header["origin"] = []string{"https://app.example"}
	r.Header["Origin"] = []string{"https://app.example"}
	w = httptest.NewRecorder()
	originProtection(trusted, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("duplicate header keys granted trust") })).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("case-insensitive repeated Origin was accepted")
	}
}
