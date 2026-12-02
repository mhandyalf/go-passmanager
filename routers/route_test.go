package routers

import (
	"strings"
	"testing"
)

func TestDefaultOriginsOnlyAllowLocalDevelopmentAndHTTPSProduction(t *testing.T) {
	t.Setenv("CORS_ORIGINS", "")
	origins := allowedOrigins()
	for _, origin := range origins {
		if strings.HasPrefix(origin, "http://") && !strings.HasPrefix(origin, "http://localhost:") && !strings.HasPrefix(origin, "http://127.0.0.1:") {
			t.Errorf("insecure non-local origin in default allowlist: %q", origin)
		}
	}
}

func TestConfiguredOriginsFilterOutInsecureRemoteOrigins(t *testing.T) {
	t.Setenv("CORS_ORIGINS", "https://app.example.com,http://evil.example.com,http://localhost:5173")
	origins := allowedOrigins()
	if len(origins) != 2 || origins[0] != "https://app.example.com" || origins[1] != "http://localhost:5173" {
		t.Fatalf("allowedOrigins() = %#v", origins)
	}
}
