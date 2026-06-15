package domain

import "context"

// Provider is the strategy interface every commit-message channel implements,
// whether it talks to an HTTP API or shells out to a CLI agent. New providers
// extend ggit simply by satisfying this interface and registering themselves.
type Provider interface {
	// Name identifies the provider (used in log messages).
	Name() string
	// Suggest returns a single commit message for the given staged diff.
	Suggest(ctx context.Context, d Diff) (string, error)
}

// GitRepo is the port the use case depends on for git access. The git adapter
// implements it; the use case never shells out to git directly.
type GitRepo interface {
	// StagedDiff returns the staged changes (`git diff --cached`).
	StagedDiff(ctx context.Context) (Diff, error)
	// WriteCommitMsg writes msg to the top of the commit-message file at path,
	// preserving any existing content (e.g. git's comment block) below it.
	WriteCommitMsg(path, msg string) error
	// Commit creates a commit with the given message.
	Commit(ctx context.Context, msg string) error
}
