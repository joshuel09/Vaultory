package origin

import (
	"strings"
	"testing"
)

func TestCanonicalTrustedOrigins(t *testing.T) {
	set, err := ParseList(" https://APP.example:443,https://app.example, http://localhost:3000, https://[2001:db8::1]:443 ")
	if err != nil || !set.Configured() {
		t.Fatalf("valid origin set refused: %v", err)
	}
	if len(set.allowed) != 3 {
		t.Fatal("canonical duplicates were not collapsed")
	}
	for _, value := range []string{"https://app.example", "HTTPS://APP.EXAMPLE:443", "\thttps://app.example ", "http://localhost:3000", "https://[2001:0db8:0:0:0:0:0:1]"} {
		if !set.Allows(value) {
			t.Errorf("trusted case refused: %q", value)
		}
	}
	for _, value := range []string{"http://app.example", "https://app.example:444", "https://app.example.evil", "https://app.example.", "https://app.example/", "https://app.example?", "https://app.example#", "null", "", "https://app.example https://app.example"} {
		if set.Allows(value) {
			t.Errorf("untrusted case accepted: %q", value)
		}
	}
}

func TestInvalidOriginConfigurationFailsClosed(t *testing.T) {
	for _, value := range []string{"", " ", ",", "https://app.example,", "*", "null", "ftp://app.example", "https://*.example", "https://private-canary:secret@app.example", "https://app.example/", "https://app.example?q=x", "https://app.example#x", "https://app.example:", "https://app.example:0", "https://app.example:65536", "https://app.example:bad", "https://bad_host.example", "https://-bad.example", "https://app..example", "https://éxample.test", "https://127.0.0.999", "http://[fe80::1%25eth0]", "https://[app.example]", "https://app.example\n"} {
		set, err := ParseList(value)
		if err == nil || set.Configured() || set.Allows("https://app.example") {
			t.Errorf("invalid configuration accepted: %q", value)
		}
		if err != nil && strings.Contains(err.Error(), "private-canary") {
			t.Fatal("configuration diagnostic exposed its input")
		}
	}
	if (Set{}).Configured() || (Set{}).Allows("https://app.example") {
		t.Fatal("zero set grants trust")
	}
}

func TestExplicitTrailingDotAndPortIdentities(t *testing.T) {
	set, err := ParseList("https://app.example.,http://127.0.0.1:80,https://app.example:0444")
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"https://APP.EXAMPLE.:443", "http://127.0.0.1", "https://app.example:444"} {
		if !set.Allows(value) {
			t.Errorf("explicit identity refused: %q", value)
		}
	}
	for _, value := range []string{"https://app.example", "https://127.0.0.1", "http://127.0.0.1:81"} {
		if set.Allows(value) {
			t.Errorf("distinct identity accepted: %q", value)
		}
	}
}
