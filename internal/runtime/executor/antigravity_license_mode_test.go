package executor

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

func TestResolveAntigravityAICodeTargetPerCredentialLicense(t *testing.T) {
	t.Setenv("USE_AICODE", "")
	cfg := &config.Config{}
	licensed := &cliproxyauth.Auth{Provider: "antigravity", Metadata: map[string]any{
		"project_id": "gen-lang-client-0000000000", "aicode_location": "global",
	}}
	consumer := &cliproxyauth.Auth{Provider: "antigravity", Metadata: map[string]any{"project_id": "aicode-consumers"}}

	if mode, use, _ := resolveAntigravityAICodeTarget(cfg, licensed, cliproxyauth.AntigravityModelSelection{}); !use || mode != config.AntigravityAICodeEndpointModeV1Alpha {
		t.Fatalf("licensed credential: mode=%q use=%v, want v1alpha/true", mode, use)
	}
	if mode, use, _ := resolveAntigravityAICodeTarget(cfg, consumer, cliproxyauth.AntigravityModelSelection{}); use || mode != config.AntigravityAICodeEndpointModeV1Internal {
		t.Fatalf("consumer credential: mode=%q use=%v, want v1internal/false", mode, use)
	}
	t.Setenv("USE_AICODE", "false")
	if _, use, _ := resolveAntigravityAICodeTarget(cfg, licensed, cliproxyauth.AntigravityModelSelection{}); use {
		t.Fatalf("USE_AICODE=false must still win over the credential")
	}
}
