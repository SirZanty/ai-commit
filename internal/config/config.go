// Package config loads ggit settings from a .env file and the environment.
// Environment variables always win over .env values.
package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config holds every runtime setting.
type Config struct {
	Provider string

	AnthropicKey string
	OpenAIKey    string
	DashscopeKey string

	ClaudeModel  string
	OpenAIModel  string
	AlibabaModel string

	AgyBin     string
	ClaudeBin  string
	CodexBin   string
	AgentModel string

	MaxDiffChars int
}

// Load reads .env (if present in the working directory) then resolves config
// from the environment, applying defaults.
func Load() Config {
	loadDotEnv(".env")

	return Config{
		Provider:     getenv("GGIT_PROVIDER", "agy"),
		AnthropicKey: os.Getenv("ANTHROPIC_API_KEY"),
		OpenAIKey:    os.Getenv("OPENAI_API_KEY"),
		DashscopeKey: os.Getenv("DASHSCOPE_API_KEY"),
		ClaudeModel:  getenv("CLAUDE_MODEL", "claude-haiku-4-5-20251001"),
		OpenAIModel:  getenv("OPENAI_MODEL", "gpt-4o-mini"),
		AlibabaModel: getenv("ALIBABA_MODEL", "qwen-turbo"),
		AgyBin:       getenv("AGY_BIN", "agy"),
		ClaudeBin:    getenv("CLAUDE_BIN", "claude"),
		CodexBin:     getenv("CODEX_BIN", "codex"),
		AgentModel:   os.Getenv("AGENT_MODEL"),
		MaxDiffChars: getenvInt("GGIT_MAX_DIFF_CHARS", 7000),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// loadDotEnv parses a minimal KEY=VALUE .env file. Lines that are blank or
// start with '#' are ignored; surrounding quotes are stripped. It never
// overrides a variable already set in the environment.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
}
