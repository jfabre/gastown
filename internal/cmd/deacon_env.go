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
