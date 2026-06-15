// Package provider selects a concrete strategy from configuration. This is the
// single place that maps a provider name to an implementation — adding a new
// channel means adding one case here.
package provider

import (
	"fmt"
	"strings"

	"ggit/internal/adapter/provider/agent"
	"ggit/internal/adapter/provider/api"
	"ggit/internal/config"
	"ggit/internal/domain"
)

// New builds the provider named by cfg.Provider.
func New(cfg config.Config) (domain.Provider, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Provider)) {
	// ── API-key providers ──────────────────────────────────────────────
	case "claude", "anthropic":
		return api.NewAnthropic(cfg.AnthropicKey, cfg.ClaudeModel), nil
	case "openai":
		return api.NewOpenAI(cfg.OpenAIKey, cfg.OpenAIModel), nil
	case "alibaba", "qwen", "dashscope":
		return api.NewAlibaba(cfg.DashscopeKey, cfg.AlibabaModel), nil

	// ── CLI-agent providers ────────────────────────────────────────────
	case "agy":
		return agent.New("agy", cfg.AgyBin, []string{"-p"}, cfg.AgentModel), nil
	case "claude-cli":
		return agent.New("claude-cli", cfg.ClaudeBin, []string{"-p"}, cfg.AgentModel), nil
	case "codex":
		return agent.New("codex", cfg.CodexBin, []string{"exec"}, cfg.AgentModel), nil

	default:
		return nil, fmt.Errorf(
			"unknown provider %q (use: claude | openai | alibaba | agy | claude-cli | codex)",
			cfg.Provider,
		)
	}
}
