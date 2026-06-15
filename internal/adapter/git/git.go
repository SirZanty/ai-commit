// Package git implements the domain.GitRepo port by shelling out to git.
package git

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"

	"ggit/internal/domain"
)

// Repo runs git commands in the current working directory.
type Repo struct{}

// New returns a git adapter.
func New() *Repo { return &Repo{} }

// StagedDiff returns the staged stat summary and full patch.
func (r *Repo) StagedDiff(ctx context.Context) (domain.Diff, error) {
	stat, _ := capture(ctx, "git", "diff", "--cached", "--stat")
	patch, err := capture(ctx, "git", "diff", "--cached")
	if err != nil {
		return domain.Diff{}, err
	}
	return domain.Diff{Stat: strings.TrimSpace(stat), Patch: patch}, nil
}

// WriteCommitMsg writes msg at the top of path, keeping existing content below.
func (r *Repo) WriteCommitMsg(path, msg string) error {
	existing, err := os.ReadFile(path)
	if err != nil {
		// The file may not exist yet — that's fine, we create it.
		existing = nil
	}

	var b strings.Builder
	b.WriteString(msg)
	b.WriteString("\n")
	if rest := strings.TrimSpace(string(existing)); rest != "" {
		b.WriteString("\n")
		b.Write(existing)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// Commit creates a commit, streaming git's output to the terminal.
func (r *Repo) Commit(ctx context.Context, msg string) error {
	cmd := exec.CommandContext(ctx, "git", "commit", "-m", msg)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func capture(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &bytes.Buffer{}
	err := cmd.Run()
	return out.String(), err
}
