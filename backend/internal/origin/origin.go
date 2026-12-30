// Package origin parses the explicit HTTP origins trusted by the API. It never resolves DNS.
package origin

import (
	"errors"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

// Set is immutable after construction. Its zero value trusts nothing.
type Set struct{ allowed map[string]struct{} }

// ParseList validates every comma-separated entry; one invalid entry refuses the entire set.
// Diagnostics deliberately exclude configuration values and parser errors.
func ParseList(value string) (Set, error) {
	allowed := make(map[string]struct{})
	for _, entry := range strings.Split(value, ",") {
		canonical, ok := normalize(entry)
		if !ok {
			return Set{}, errors.New("invalid trusted origins")
		}
		allowed[canonical] = struct{}{}
	}
	return Set{allowed: allowed}, nil
}

func (s Set) Configured() bool { return len(s.allowed) > 0 }
func (s Set) Allows(value string) bool {
	canonical, ok := normalize(value)
	if !ok {
		return false
	}
	_, ok = s.allowed[canonical]
	return ok
}

func normalize(value string) (string, bool) {
	value = strings.Trim(value, " \t")
	if value == "" || strings.ContainsAny(value, "?#%") {
		return "", false
	}
	for _, c := range []byte(value) {
		if c <= ' ' || c >= 127 {
			return "", false
		}
	}
	u, err := url.Parse(value)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme != "http" && scheme != "https") || u.Host == "" || u.User != nil || u.Opaque != "" || u.Path != "" || u.RawPath != "" || strings.HasSuffix(u.Host, ":") {
		return "", false
	}
	host := strings.ToLower(u.Hostname())
	if ip, err := netip.ParseAddr(host); err == nil {
		if ip.Zone() != "" || (ip.Is6() != strings.HasPrefix(u.Host, "[")) {
			return "", false
		}
		host = ip.String()
		if ip.Is6() {
			host = "[" + host + "]"
		}
	} else {
		if strings.ContainsAny(u.Host, "[]") || !validHostname(host) {
			return "", false
		}
	}
	port := u.Port()
	if port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return "", false
		}
		if (scheme == "http" && n == 80) || (scheme == "https" && n == 443) {
			port = ""
		} else {
			port = strconv.Itoa(n)
		}
	}
	result := scheme + "://" + host
	if port != "" {
		result += ":" + port
	}
	return result, true
}

func validHostname(host string) bool {
	name := strings.TrimSuffix(host, ".")
	if len(name) == 0 || len(name) > 253 {
		return false
	}
	numeric := true
	for _, c := range name {
		if (c < '0' || c > '9') && c != '.' {
			numeric = false
		}
	}
	// Numeric IPv4-looking names must have parsed as an IP, rather than becoming DNS names.
	if numeric {
		return false
	}
	alnum := func(c byte) bool { return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' }
	for _, label := range strings.Split(name, ".") {
		if len(label) == 0 || len(label) > 63 || !alnum(label[0]) || !alnum(label[len(label)-1]) {
			return false
		}
		for i := range label {
			if !alnum(label[i]) && label[i] != '-' {
				return false
			}
		}
	}
	return true
}
