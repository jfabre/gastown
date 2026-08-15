package cmd

import (
	"fmt"
	"os/exec"

	"github.com/steveyegge/gastown/internal/config"
	"github.com/steveyegge/gastown/internal/session"
)

type deaconStartup struct {
	townRoot       string
	sessionName    string
	deaconDir      string
	effectiveAgent string
	command        string
	env            map[string]string
	runtimeConfig  *config.RuntimeConfig
}

type commandLookup func(string) (string, error)

func prepareDeaconStartup(
	townRoot, deaconDir, runtimeConfigDir, sessionName, agentOverride, prompt string,
	lookPath commandLookup,
) (*deaconStartup, error) {
	runtimeConfig, effectiveAgent, err := resolveEffectiveDeaconRuntime(
		townRoot,
		deaconDir,
		agentOverride,
		lookPath,
	)
	if err != nil {
		return nil, err
	}

	envVars := buildDeaconSessionEnv(
		townRoot,
		runtimeConfigDir,
		sessionName,
		effectiveAgent,
		runtimeConfig,
	)
	startupCmd, err := config.BuildStartupCommandFromRuntimeConfig(
		envVars,
		deaconDir,
		prompt,
		effectiveAgent,
		runtimeConfig,
	)
	if err != nil {
		return nil, fmt.Errorf("building startup command: %w", err)
	}

	return &deaconStartup{
		townRoot:       townRoot,
		sessionName:    sessionName,
		deaconDir:      deaconDir,
		effectiveAgent: effectiveAgent,
		command:        startupCmd,
		env:            envVars,
		runtimeConfig:  runtimeConfig,
	}, nil
}

func resolveEffectiveDeaconRuntime(
	townRoot, deaconDir, agentOverride string,
	lookPath commandLookup,
) (*config.RuntimeConfig, string, error) {
	effectiveAgent := agentOverride
	if effectiveAgent == "" {
		effectiveAgent, _ = config.ResolveRoleAgentName("deacon", townRoot, deaconDir)
	}

	runtimeConfig, resolvedAgent, err := config.ResolveAgentConfigWithOverride(
		townRoot,
		deaconDir,
		effectiveAgent,
	)
	if err != nil {
		return nil, "", fmt.Errorf("resolving deacon runtime %q: %w", effectiveAgent, err)
	}
	if resolvedAgent == "" {
		resolvedAgent = runtimeConfig.ResolvedAgent
	}
	if resolvedAgent == "" {
		return nil, "", fmt.Errorf("resolving deacon runtime %q: empty resolved agent", effectiveAgent)
	}
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	if _, err := lookPath(runtimeConfig.Command); err != nil {
		return nil, "", fmt.Errorf(
			"deacon runtime %q command %q is unavailable: %w",
			resolvedAgent,
			runtimeConfig.Command,
			err,
		)
	}

	return runtimeConfig, resolvedAgent, nil
}

func buildDeaconSessionEnv(
	townRoot, runtimeConfigDir, sessionName, effectiveAgent string,
	runtimeConfig *config.RuntimeConfig,
) map[string]string {
	envVars := config.AgentEnv(config.AgentEnvConfig{
		Role:             "deacon",
		TownRoot:         townRoot,
		RuntimeConfigDir: runtimeConfigDir,
		Agent:            effectiveAgent,
		SessionName:      sessionName,
	})
	return session.MergeRuntimeLivenessEnv(envVars, runtimeConfig)
}
