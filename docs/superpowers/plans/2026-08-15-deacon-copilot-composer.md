# Deacon Copilot Composer Delivery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ensure Deacon nudges use Copilot's control-client Enter path instead of leaving messages stranded in the composer.

**Architecture:** Repair the current tmux session metadata immediately, then make command-driven Deacon startup merge the resolved runtime's liveness metadata into the environment before session creation. Reuse `session.MergeRuntimeLivenessEnv`, which already handles defaults, explicit overrides, and process-name resolution for daemon-managed startup.

**Tech Stack:** Go, tmux 3.6b, Gas Town runtime configuration, Go `testing`, Make.

## Global Constraints

- Preserve explicit `--agent` overrides.
- Keep the change limited to Deacon startup; do not alter other role delivery paths.
- Fail before session creation if existing startup configuration cannot be resolved.
- Preserve the existing uncommitted Deacon auto-respawn patch already present in the installed dirty build.
- Install to `/Users/jeremy/.local/bin/gt`.

---

## File Structure

- `internal/cmd/deacon.go`: use a focused environment builder before creating the Deacon tmux session; retain the existing auto-respawn changes in this file.
- `internal/cmd/deacon_env.go`: construct Deacon's base environment and merge resolved liveness metadata.
- `internal/cmd/deacon_env_test.go`: verify default role metadata and explicit override precedence.

### Task 1: Repair the Live Deacon Session

**Files:** None.

**Interfaces:**
- Consumes: tmux session `hq-deacon`; configured alias `gpt-5.6-terra`.
- Produces: live session metadata `GT_AGENT=gpt-5.6-terra` and `GT_PROCESS_NAMES=copilot`.

- [ ] **Step 1: Restart Deacon to clear stranded composer text**

```bash
gt deacon restart
```

Expected: `✓ Deacon session started`.

- [ ] **Step 2: Add the missing runtime metadata to the restarted session**

```bash
tmux -L gt-50a70e set-environment -t hq-deacon GT_AGENT gpt-5.6-terra
tmux -L gt-50a70e set-environment -t hq-deacon GT_PROCESS_NAMES copilot
```

Expected: both commands exit 0.

- [ ] **Step 3: Verify the live metadata**

```bash
test "$(tmux -L gt-50a70e show-environment -t hq-deacon GT_AGENT)" = "GT_AGENT=gpt-5.6-terra"
test "$(tmux -L gt-50a70e show-environment -t hq-deacon GT_PROCESS_NAMES)" = "GT_PROCESS_NAMES=copilot"
```

Expected: both assertions exit 0.

- [ ] **Step 4: Verify immediate nudge submission**

```bash
gt nudge deacon --mode=immediate "Composer delivery probe: acknowledge this message."
sleep 3
gt peek deacon | tail -30
```

Expected: Deacon processes or acknowledges the probe; the probe is not left after the `❯` composer prompt.

### Task 2: Add the Deacon Startup Regression Fix

**Files:**
- Create: `internal/cmd/deacon_env.go`
- Create: `internal/cmd/deacon_env_test.go`
- Modify: `internal/cmd/deacon.go:561-568`

**Interfaces:**
- Consumes: `config.AgentEnvConfig`, `*config.RuntimeConfig`, and `session.MergeRuntimeLivenessEnv`.
- Produces: `buildDeaconSessionEnv(townRoot, runtimeConfigDir, sessionName, agentOverride string, runtimeConfig *config.RuntimeConfig) map[string]string`.

- [ ] **Step 1: Write failing tests for default and explicit agent metadata**

Create `internal/cmd/deacon_env_test.go`:

```go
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
```

- [ ] **Step 2: Run the tests and verify RED**

```bash
go test ./internal/cmd -run 'TestBuildDeaconSessionEnv' -count=1
```

Expected: build failure containing `undefined: buildDeaconSessionEnv`.

- [ ] **Step 3: Implement the focused environment builder**

Create `internal/cmd/deacon_env.go`:

```go
package cmd

import (
	"github.com/steveyegge/gastown/internal/config"
	"github.com/steveyegge/gastown/internal/session"
)

func buildDeaconSessionEnv(
	townRoot, runtimeConfigDir, sessionName, agentOverride string,
	runtimeConfig *config.RuntimeConfig,
) map[string]string {
	envVars := config.AgentEnv(config.AgentEnvConfig{
		Role:             "deacon",
		TownRoot:         townRoot,
		RuntimeConfigDir: runtimeConfigDir,
		Agent:            agentOverride,
		SessionName:      sessionName,
	})
	return session.MergeRuntimeLivenessEnv(envVars, runtimeConfig)
}
```

- [ ] **Step 4: Route command-driven Deacon startup through the builder**

In `internal/cmd/deacon.go`, replace the direct `config.AgentEnv` block with:

```go
	envVars := buildDeaconSessionEnv(
		townRoot,
		runtimeConfigDir,
		sessionName,
		agentOverride,
		runtimeConfig,
	)
```

Do not remove or alter the existing `enableDeaconAutoRespawn` call.

- [ ] **Step 5: Run targeted tests and verify GREEN**

```bash
go test ./internal/cmd -run 'Test(BuildDeaconSessionEnv|EnableDeaconAutoRespawn)' -count=1
```

Expected: `ok github.com/steveyegge/gastown/internal/cmd`.

- [ ] **Step 6: Format and rerun tests**

```bash
gofmt -w internal/cmd/deacon_env.go internal/cmd/deacon_env_test.go internal/cmd/deacon.go
go test ./internal/cmd -run 'Test(BuildDeaconSessionEnv|EnableDeaconAutoRespawn)' -count=1
```

Expected: tests pass with no formatting changes remaining.

- [ ] **Step 7: Commit the reproducible Deacon startup fixes**

The current installed dirty build already contains the auto-respawn edits in
`internal/cmd/deacon.go` and `internal/cmd/deacon_start_test.go`. Include those
existing Deacon startup changes so the rebuilt artifact is reproducible.

```bash
git add internal/cmd/deacon.go \
  internal/cmd/deacon_start_test.go \
  internal/cmd/deacon_env.go \
  internal/cmd/deacon_env_test.go
git commit -m "fix(deacon): preserve Copilot runtime metadata"
```

Expected: one commit containing only Deacon startup and its tests.

### Task 3: Build, Install, and Verify the Durable Fix

**Files:** None.

**Interfaces:**
- Consumes: committed Deacon startup fix and existing Make targets.
- Produces: `/Users/jeremy/.local/bin/gt` and a correctly configured `hq-deacon` session.

- [ ] **Step 1: Run the complete focused package tests**

```bash
go test ./internal/cmd ./internal/session -count=1
```

Expected: both packages report `ok`.

- [ ] **Step 2: Build the existing binaries**

```bash
make build
```

Expected: `gt`, `gt-proxy-server`, and `gt-proxy-client` build successfully.

- [ ] **Step 3: Install through the existing Make target**

```bash
SKIP_UPDATE_CHECK=1 make install
```

Expected: `Installed gt to /Users/jeremy/.local/bin/gt` and daemon restart succeeds.

- [ ] **Step 4: Verify installed artifact provenance**

```bash
test "$(shasum -a 256 ./gt | awk '{print $1}')" = \
  "$(shasum -a 256 /Users/jeremy/.local/bin/gt | awk '{print $1}')"
test "$(command -v gt)" = "/Users/jeremy/.local/bin/gt"
```

Expected: both assertions exit 0.

- [ ] **Step 5: Restart Deacon using the durable startup path**

```bash
gt deacon restart
```

Expected: `✓ Deacon session started`.

- [ ] **Step 6: Verify durable runtime metadata**

```bash
test "$(tmux -L gt-50a70e show-environment -t hq-deacon GT_AGENT)" = "GT_AGENT=gpt-5.6-terra"
test "$(tmux -L gt-50a70e show-environment -t hq-deacon GT_PROCESS_NAMES)" = "GT_PROCESS_NAMES=copilot"
```

Expected: both assertions exit 0 without manual `tmux set-environment`.

- [ ] **Step 7: Verify end-to-end composer submission**

```bash
gt nudge deacon --mode=immediate "Durable composer delivery probe: acknowledge this message."
sleep 3
gt peek deacon | tail -30
```

Expected: the probe is processed or acknowledged and is not left after the `❯` composer prompt.

- [ ] **Step 8: Confirm other active roles retain Copilot metadata**

```bash
for session_name in hq-mayor bs-witness rt-witness sd-witness; do
  test "$(tmux -L gt-50a70e show-environment -t "$session_name" GT_PROCESS_NAMES)" = \
    "GT_PROCESS_NAMES=copilot"
done
```

Expected: every assertion exits 0.
