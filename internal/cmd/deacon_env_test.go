package cmd

import (
	"testing"

	"github.com/steveyegge/gastown/internal/config"
)

func TestBuildDeaconSessionEnvUsesResolvedRuntime(t *testing.T) {
	rc := &config.RuntimeConfig{
		Command:       "copilot",
		ResolvedAgent: "gpt-5.6-terra",
	}

	env := buildDeaconSessionEnv("/town", "/config", "hq-deacon", "", rc)

	if got := env["GT_AGENT"]; got != "gpt-5.6-terra" {
		t.Fatalf("GT_AGENT = %q, want %q", got, "gpt-5.6-terra")
	}
	if got := env["GT_PROCESS_NAMES"]; got != "copilot" {
		t.Fatalf("GT_PROCESS_NAMES = %q, want %q", got, "copilot")
	}
}

func TestBuildDeaconSessionEnvPreservesExplicitOverride(t *testing.T) {
	rc := &config.RuntimeConfig{
		Command:       "copilot",
		ResolvedAgent: "gpt-5.6-terra",
	}

	env := buildDeaconSessionEnv("/town", "/config", "hq-deacon", "codex", rc)

	if got := env["GT_AGENT"]; got != "codex" {
		t.Fatalf("GT_AGENT = %q, want %q", got, "codex")
	}
	if got := env["GT_PROCESS_NAMES"]; got != "codex" {
		t.Fatalf("GT_PROCESS_NAMES = %q, want %q", got, "codex")
	}
}
