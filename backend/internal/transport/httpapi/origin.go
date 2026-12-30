package httpapi

import (
	"net/http"
	"strings"

	"github.com/joshuel09/vaultory/backend/internal/origin"
)

// Source validation precedes routing, identity resolution and body decoding, including unknown
// unsafe API operations. Host and forwarding headers never contribute trust.
func originProtection(trusted origin.Set, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS" || (r.URL.Path != "/api" && !strings.HasPrefix(r.URL.Path, "/api/")) {
			next.ServeHTTP(w, r)
			return
		}
		varySource(w.Header())
		origins, present := sourceValues(r.Header, "Origin")
		sites, _ := sourceValues(r.Header, "Sec-Fetch-Site")
		site := ""
		if len(sites) == 1 {
			site = strings.Trim(sites[0], " \t")
		}
		veto := site == "cross-site" || site == "same-site" || site == "none"
		allowed := trusted.Configured() && !veto
		if present {
			allowed = allowed && len(origins) == 1 && trusted.Allows(origins[0])
		} else {
			allowed = allowed && site == "same-origin"
		}
		if !allowed {
			w.Header().Set("Cache-Control", "no-store")
			WriteError(w, http.StatusForbidden, CodeInvalidOrigin, "This request could not be verified. Refresh the page and try again.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Iterating also handles non-canonical header keys in in-process clients without weakening
// duplicate detection. Incoming net/http wire requests already have canonical keys.
func sourceValues(h http.Header, name string) ([]string, bool) {
	var values []string
	present := false
	for key, entries := range h {
		if strings.EqualFold(key, name) {
			present = true
			values = append(values, entries...)
		}
	}
	return values, present
}

func varySource(h http.Header) {
	values := h.Values("Vary")
	foundOrigin, foundSite := false, false
	for _, value := range values {
		for _, token := range strings.Split(value, ",") {
			switch strings.ToLower(strings.TrimSpace(token)) {
			case "*":
				return
			case "origin":
				foundOrigin = true
			case "sec-fetch-site":
				foundSite = true
			}
		}
	}
	if !foundOrigin {
		values = append(values, "Origin")
	}
	if !foundSite {
		values = append(values, "Sec-Fetch-Site")
	}
	h.Set("Vary", strings.Join(values, ", "))
}
