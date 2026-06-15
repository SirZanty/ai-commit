// Package agent holds CLI-agent provider strategies: instead of calling an API
// with a key, they shell out to an already-configured agent CLI (agy, claude,
// codex, ...) and capture its stdout.
package agent

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"

	"ggit/internal/domain"
)

// CLI runs an agent binary once in non-interactive ("print") mode, passing the
// prompt as the final argument and reading the answer from stdout.
type CLI struct {
	name string
	bin  string
	// args are the fixed flags before the prompt, e.g. ["-p"] for `agy -p <prompt>`
	// or ["exec"] for `codex exec <prompt>`.
	args  []string
	model string // optional; appended as `--model <model>` when set
}

// New builds a CLI-agent provider.
func New(name, bin string, args []string, model string) *CLI {
	return &CLI{name: name, bin: bin, args: args, model: model}
}

func (c *CLI) Name() string { return c.name }

func (c *CLI) Suggest(ctx context.Context, d domain.Diff) (string, error) {
	prompt := domain.BuildAgentPrompt(d)

	args := append([]string{}, c.args...)
	if c.model != "" {
		args = append(args, "--model", c.model)
	}
	args = append(args, prompt)

	cmd := exec.CommandContext(ctx, c.bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := stderr.String()
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s (%s): %s", c.name, c.bin, msg)
	}
	return stdout.String(), nil
}
