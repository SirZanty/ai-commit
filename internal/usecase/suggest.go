// Package usecase orchestrates commit-message suggestion: read the staged diff
// through the git port, truncate it, and ask the configured provider.
package usecase

import (
	"context"

	"ggit/internal/domain"
)

// Service generates (and optionally commits) AI commit messages.
type Service struct {
	repo     domain.GitRepo
	provider domain.Provider
	maxDiff  int
}

// New wires the service with a git port, a provider strategy, and the max diff
// size (in characters) to send to the provider. maxDiff <= 0 means no limit.
func New(repo domain.GitRepo, provider domain.Provider, maxDiff int) *Service {
	return &Service{repo: repo, provider: provider, maxDiff: maxDiff}
}

// ProviderName reports the active provider, for logging.
func (s *Service) ProviderName() string { return s.provider.Name() }

// Generate returns a commit message for the staged changes. It returns an empty
// string (no error) when nothing is staged.
func (s *Service) Generate(ctx context.Context) (string, error) {
	diff, err := s.repo.StagedDiff(ctx)
	if err != nil {
		return "", err
	}
	if diff.IsEmpty() {
		return "", nil
	}
	if s.maxDiff > 0 && len(diff.Patch) > s.maxDiff {
		diff.Patch = diff.Patch[:s.maxDiff] + "\n\n... (diff truncated)"
	}

	msg, err := s.provider.Suggest(ctx, diff)
	if err != nil {
		return "", err
	}
	return domain.CleanMessage(msg), nil
}

// WriteToFile writes the suggestion into a commit-message file (hook mode).
func (s *Service) WriteToFile(path, msg string) error {
	return s.repo.WriteCommitMsg(path, msg)
}

// Commit creates a commit with the given message (terminal mode).
func (s *Service) Commit(ctx context.Context, msg string) error {
	return s.repo.Commit(ctx, msg)
}
