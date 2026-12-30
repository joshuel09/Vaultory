package unit

import (
	"strings"
	"testing"

	"github.com/joshuel09/vaultory/backend/internal/config"
)

func TestOriginConfigurationRequiredAndPrivate(t *testing.T) {
	t.Setenv("VAULTORY_DATABASE_URL", "postgres://localhost/test")
	t.Setenv("VAULTORY_SESSION_SECRET", "fixture-only-not-a-real-secret-for-origin-config")
	t.Setenv("VAULTORY_IMAGE_STORE", "filesystem")
	t.Setenv("VAULTORY_IMAGE_STORE_PATH", t.TempDir())
	for _, value := range []string{"", "https://private-config-canary/", "*"} {
		t.Setenv("VAULTORY_TRUSTED_ORIGINS", value)
		_, err := config.Load()
		if err == nil || !strings.Contains(err.Error(), "VAULTORY_TRUSTED_ORIGINS") {
			t.Fatal("missing/invalid trusted origins did not refuse startup")
		}
		if strings.Contains(err.Error(), "private-config-canary") {
			t.Fatal("startup diagnostic copied origin configuration")
		}
	}
	t.Setenv("VAULTORY_TRUSTED_ORIGINS", "https://app.example")
	if _, err := config.Load(); err != nil {
		t.Fatalf("valid startup refused: %v", err)
	}
}
