package cmd

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/steveyegge/gastown/internal/config"
)

func TestPrepareDeaconStartupUsesConfiguredRuntime(t *testing.T) {
	townRoot := t.TempDir()
	settings := config.NewTownSettings()
	settings.RoleAgents["deacon"] = "copilot"
	if err := config.SaveTownSettings(config.TownSettingsPath(townRoot), settings); err != nil {
		t.Fatalf("SaveTownSettings: %v", err)
	}

	startup, err := prepareDeaconStartup(
		townRoot,
		filepath.Join(townRoot, "deacon"),
		"/config",
		"hq-deacon",
		"",
		"start patrol",
		func(command string) (string, error) { return command, nil },
	)
	if err != nil {
		t.Fatalf("prepareDeaconStartup() error = %v", err)
	}

	if startup.effectiveAgent != "copilot" {
		t.Fatalf("effectiveAgent = %q, want %q", startup.effectiveAgent, "copilot")
	}
	if got := startup.env["GT_AGENT"]; got != "copilot" {
		t.Fatalf("GT_AGENT = %q, want %q", got, "copilot")
	}
	if got := startup.env["GT_PROCESS_NAMES"]; got != "copilot" {
		t.Fatalf("GT_PROCESS_NAMES = %q, want %q", got, "copilot")
	}
	if !strings.Contains(startup.command, "copilot") {
		t.Fatalf("command = %q, want Copilot runtime", startup.command)
	}
}

func TestPrepareDeaconStartupPreservesSimpleExplicitOverride(t *testing.T) {
	townRoot := t.TempDir()

	startup, err := prepareDeaconStartup(
		townRoot,
		filepath.Join(townRoot, "deacon"),
		"/config",
		"hq-deacon",
		"codex",
		"start patrol",
		func(command string) (string, error) { return command, nil },
	)
	if err != nil {
		t.Fatalf("prepareDeaconStartup() error = %v", err)
	}

	if startup.effectiveAgent != "codex" {
		t.Fatalf("effectiveAgent = %q, want %q", startup.effectiveAgent, "codex")
	}
	if got := startup.env["GT_AGENT"]; got != "codex" {
		t.Fatalf("GT_AGENT = %q, want %q", got, "codex")
	}
	if got := startup.env["GT_PROCESS_NAMES"]; got != "codex" {
		t.Fatalf("GT_PROCESS_NAMES = %q, want %q", got, "codex")
	}
	if !strings.Contains(startup.command, "codex") {
		t.Fatalf("command = %q, want Codex runtime", startup.command)
	}
}

func TestPrepareDeaconStartupDerivesMetadataFromMultiwordOverride(t *testing.T) {
	townRoot := t.TempDir()

	startup, err := prepareDeaconStartup(
		townRoot,
		filepath.Join(townRoot, "deacon"),
		"/config",
		"hq-deacon",
		"opencode acp",
		"start patrol",
		func(command string) (string, error) { return command, nil },
	)
	if err != nil {
		t.Fatalf("prepareDeaconStartup() error = %v", err)
	}

	if startup.effectiveAgent != "opencode" {
		t.Fatalf("effectiveAgent = %q, want %q", startup.effectiveAgent, "opencode")
	}
	if got := startup.env["GT_AGENT"]; got != "opencode" {
		t.Fatalf("GT_AGENT = %q, want %q", got, "opencode")
	}
	if got := startup.env["GT_PROCESS_NAMES"]; got != "opencode,node,bun" {
		t.Fatalf("GT_PROCESS_NAMES = %q, want %q", got, "opencode,node,bun")
	}
	if !strings.Contains(startup.command, "opencode") || !strings.Contains(startup.command, " acp") {
		t.Fatalf("command = %q, want opencode acp runtime", startup.command)
	}
	if !strings.Contains(startup.command, "GT_AGENT=opencode") {
		t.Fatalf("command = %q, want GT_AGENT from effective runtime", startup.command)
	}
	if !strings.Contains(startup.command, "GT_PROCESS_NAMES=opencode,node,bun") {
		t.Fatalf("command = %q, want process names from effective runtime", startup.command)
	}
}

func TestPrepareDeaconStartupRejectsInvalidConfiguredRuntime(t *testing.T) {
	townRoot := t.TempDir()
	settings := config.NewTownSettings()
	settings.RoleAgents["deacon"] = "missing-deacon-runtime"
	if err := config.SaveTownSettings(config.TownSettingsPath(townRoot), settings); err != nil {
		t.Fatalf("SaveTownSettings: %v", err)
	}

	_, err := prepareDeaconStartup(
		townRoot,
		filepath.Join(townRoot, "deacon"),
		"/config",
		"hq-deacon",
		"",
		"start patrol",
		func(command string) (string, error) {
			return "", errors.New("not found")
		},
	)
	if err == nil {
		t.Fatal("prepareDeaconStartup() error = nil, want runtime resolution failure")
	}
}

func TestPrepareDeaconStartupRejectsUnavailableRuntimeCommand(t *testing.T) {
	townRoot := t.TempDir()
	settings := config.NewTownSettings()
	settings.RoleAgents["deacon"] = "copilot"
	if err := config.SaveTownSettings(config.TownSettingsPath(townRoot), settings); err != nil {
		t.Fatalf("SaveTownSettings: %v", err)
	}

	_, err := prepareDeaconStartup(
		townRoot,
		filepath.Join(townRoot, "deacon"),
		"/config",
		"hq-deacon",
		"",
		"start patrol",
		func(command string) (string, error) {
			return "", errors.New("not found")
		},
	)
	if err == nil {
		t.Fatal("prepareDeaconStartup() error = nil, want unavailable command failure")
	}
}
