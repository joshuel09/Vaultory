//go:build integration

package contract

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// Use the raw client: h.do intentionally supplies the source for existing write contracts.
func TestRawWritesRefuseBeforeAuthentication(t *testing.T) {
	h := newHarness(t)
	cookie := h.sessionFor(t, "first")
	for _, route := range []struct{ method, path string }{{"POST", "/api/collectibles"}, {"PUT", "/api/collectibles/00000000-0000-0000-0000-000000000000"}, {"DELETE", "/api/collectibles/00000000-0000-0000-0000-000000000000"}, {"POST", "/api/trash/00000000-0000-0000-0000-000000000000/restore"}, {"DELETE", "/api/trash/00000000-0000-0000-0000-000000000000"}, {"POST", "/api/images"}} {
		for _, signedIn := range []bool{false, true} {
			req, err := http.NewRequest(route.method, h.server.URL+route.path, strings.NewReader("malformed body"))
			if err != nil {
				t.Fatal(err)
			}
			if signedIn {
				req.AddCookie(cookie)
			}
			resp, err := h.server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != 403 || resp.Header.Get("Cache-Control") != "no-store" || !strings.Contains(string(body), `"code":"invalid_origin"`) {
				t.Fatalf("%s %s did not return generic source refusal", route.method, route.path)
			}
			if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Fatal("refusal lost response security headers")
			}
		}
		req, err := http.NewRequest(route.method, h.server.URL+route.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", "http://vaultory.test")
		resp, err := h.server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Fatalf("accepted source bypassed authentication: %d", resp.StatusCode)
		}
	}
}
