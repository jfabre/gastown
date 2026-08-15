# Deacon Copilot Composer Delivery Design

## Problem

The installed `gt` binary contains the Copilot control-client submission path,
but the `hq-deacon` tmux session does not export `GT_AGENT` or
`GT_PROCESS_NAMES`. Without `GT_PROCESS_NAMES=copilot`, nudge delivery treats
Deacon as a generic runtime and injects Enter directly into the detached pane.
Copilot can ignore that Enter and leave the message in its composer.

Other roles export the expected metadata and use the patched submission path.
The defect is limited to Deacon startup when no explicit `--agent` override is
provided.

## Scope

Apply an immediate repair to the active Deacon session and implement a narrow,
durable fix in Deacon startup. Do not refactor shared session startup or change
delivery behavior for other roles.

## Live Repair

1. Set `GT_AGENT=gpt-5.6-terra` and `GT_PROCESS_NAMES=copilot` in the active
   `hq-deacon` tmux session.
2. Restart Deacon to clear stranded composer input. Mail remains durable and is
   processed again after startup.
3. Verify the restarted session exports both values and that a test nudge is
   submitted rather than left at the prompt.

## Durable Fix

Deacon startup currently builds the startup command using role configuration,
but passes the raw, possibly empty `agentOverride` to `config.AgentEnv`.
Resolve the effective Deacon agent alias before constructing either the command
or environment:

- Preserve a non-empty explicit `--agent` override.
- Otherwise resolve the configured agent for the `deacon` role.
- Pass the same effective alias to startup command construction and
  `config.AgentEnv`.

This keeps command selection and tmux runtime metadata consistent.

## Error Handling

If role-agent resolution fails, Deacon startup must return an explicit error
before creating a tmux session. It must not start a session with incomplete
runtime metadata. Existing startup cleanup and error propagation remain
unchanged.

## Tests

Add focused tests covering:

1. Default Deacon startup resolves the configured role alias and exports its
   process names.
2. An explicit agent override takes precedence.
3. Resolution failure stops startup instead of producing empty metadata.

Run the targeted Deacon and tmux tests, build the existing `gt` binary, install
it to `/Users/jeremy/.local/bin/gt`, and compare the installed artifact hash
with the build output.

## Acceptance Criteria

- `hq-deacon` exports `GT_AGENT=gpt-5.6-terra`.
- `hq-deacon` exports `GT_PROCESS_NAMES=copilot`.
- A Deacon nudge is submitted and does not remain in the composer.
- The daemon and shell resolve the newly installed binary.
- Existing witness, refinery, crew, and mayor delivery behavior is unchanged.
