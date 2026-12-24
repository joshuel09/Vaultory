package httpapi

import "net/http"

// securityHeaders sets the headers every API response carries (feature 015, FR-003, FR-005).
//
// The API answers with data and images, never with a page, so its policy allows nothing to load
// from a response and nothing to frame it. Set before the handler runs, so a refusal — a 401, a
// 404, a panic recovered further out — carries them as well as a success. The service is also
// reachable directly on its own port in production, which is why it sets these itself rather than
// relying on the frontend's proxy.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}
