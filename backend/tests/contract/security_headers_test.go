//go:build integration

package contract

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Feature 015, FR-003, FR-005, FR-006: every kind of API response carries the security headers — a
// success, a refusal, an image, and a route that does not exist — so none of them can quietly lose
// them.
func TestEveryAPIResponseCarriesSecurityHeaders(t *testing.T) {
	h := newHarness(t)
	cookie := h.sessionFor(t, "a")

	uploaded := upload(t, h, "photo.jpg", "image/jpeg", jpegBytes(t, 300, 400), cookie)
	defer uploaded.Body.Close()
	if uploaded.StatusCode != http.StatusCreated {
		t.Fatal("fixture upload failed")
	}
	var img struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(uploaded.Body).Decode(&img); err != nil || img.ID == "" {
		t.Fatalf("upload a fixture image: %v", err)
	}

	cases := []struct {
		name   string
		path   string
		cookie *http.Cookie
		status int
	}{
		{"data", "/api/collectibles", cookie, http.StatusOK},
		{"refusal (no session)", "/api/collectibles", nil, http.StatusUnauthorized},
		{"image", "/api/images/" + img.ID + "/rendition", cookie, http.StatusOK},
		{"no such route", "/api/nothing-here", cookie, http.StatusNotFound},
	}
	want := map[string]string{
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"X-Frame-Options":         "DENY",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
	}
	for _, c := range cases {
		req, _ := http.NewRequest(http.MethodGet, h.server.URL+c.path, nil)
		resp := h.do(t, req, c.cookie)
		defer resp.Body.Close()
		if resp.StatusCode != c.status {
			t.Fatalf("%s: expected status%d, got%d", c.name, c.status, resp.StatusCode)
		}
		for header, value := range want {
			if got := resp.Header.Values(header); len(got) != 1 || got[0] != value {
				t.Errorf("%s (%d): %s = %q, want exactly %q", c.name, resp.StatusCode, header, got, value)
			}
		}
	}
}
