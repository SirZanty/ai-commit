package domain

import "strings"

// Diff is the staged change ggit asks a provider to describe.
type Diff struct {
	Stat  string // `git diff --cached --stat` summary
	Patch string // `git diff --cached` full patch
}

// IsEmpty reports whether there is nothing staged worth summarizing.
func (d Diff) IsEmpty() bool {
	return strings.TrimSpace(d.Patch) == ""
}
