package domain

import (
	"fmt"
	"strings"
)

// SystemPrompt frames the model as a Conventional Commits generator. CLI-agent
// providers prepend it to the user prompt; API providers pass it as a system
// message.
const SystemPrompt = "You generate concise Conventional Commits messages. " +
	"Return only the commit message, nothing else."

const promptTemplate = `You are a git commit message expert. Analyze the staged diff below and generate exactly ONE commit message following the Conventional Commits specification.

Rules:
- Format: <type>(<optional scope>): <short description>
- Types: feat | fix | docs | refactor | test | chore | style | perf
- Description: imperative mood, lowercase, no period at end, max 72 chars
- Scope: optional, refers to the part of the codebase affected (e.g. auth, terminal, hosts)
- Return ONLY the commit message — no explanation, no quotes, no extra lines

Diff summary:
%s

Diff:
%s
`

// BuildUserPrompt renders the per-diff prompt shared by all providers.
func BuildUserPrompt(d Diff) string {
	return fmt.Sprintf(promptTemplate, d.Stat, d.Patch)
}

// BuildAgentPrompt renders the full prompt for a single-shot CLI agent, folding
// the system framing into the prompt body since agents take one string.
func BuildAgentPrompt(d Diff) string {
	return SystemPrompt + "\n\n" + BuildUserPrompt(d)
}

// CleanMessage normalizes provider output into a bare commit message: trims
// whitespace and strips a surrounding ``` fence if the model added one.
func CleanMessage(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if i := strings.IndexByte(s, '\n'); i != -1 {
			s = s[i+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	return strings.TrimSpace(s)
}
