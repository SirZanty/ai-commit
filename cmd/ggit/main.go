// Command ggit suggests Conventional Commits messages with AI. It runs both as
// a Lefthook prepare-commit-msg hook and directly from the terminal.
//
// Usage:
//
//	ggit                      print a suggested message for the staged diff
//	ggit suggest              same as above
//	ggit commit               generate, confirm, and create the commit
//	ggit hook <file> <source> Lefthook mode: write the suggestion into <file>
//
// Flags (terminal modes):
//
//	--provider <name>   override GGIT_PROVIDER
//	--model <id>        override the provider's model
//	--max-diff <n>      override GGIT_MAX_DIFF_CHARS
//	--commit            create the commit (implied by the `commit` subcommand)
//	-y, --yes           skip the confirmation prompt
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"ggit/internal/adapter/git"
	"ggit/internal/adapter/provider"
	"ggit/internal/config"
	"ggit/internal/usecase"
)

// providerTimeout bounds a single suggestion call (API or CLI agent).
const providerTimeout = 120 * time.Second

// skipSources are prepare-commit-msg sources that already carry a message.
var skipSources = map[string]bool{"merge": true, "squash": true, "commit": true}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "hook" {
		runHook(os.Args[2:])
		return
	}
	runTerminal(os.Args[1:])
}

// buildService loads config (with optional overrides) and wires the service.
func buildService(providerOverride, modelOverride string, maxDiffOverride int) (*usecase.Service, error) {
	cfg := config.Load()
	if providerOverride != "" {
		cfg.Provider = providerOverride
	}
	if modelOverride != "" {
		// Apply to whichever model the chosen provider uses.
		cfg.ClaudeModel = modelOverride
		cfg.OpenAIModel = modelOverride
		cfg.AlibabaModel = modelOverride
		cfg.AgentModel = modelOverride
	}
	if maxDiffOverride > 0 {
		cfg.MaxDiffChars = maxDiffOverride
	}

	prov, err := provider.New(cfg)
	if err != nil {
		return nil, err
	}
	return usecase.New(git.New(), prov, cfg.MaxDiffChars), nil
}

// runHook is the Lefthook prepare-commit-msg path. It must never block a
// commit: any problem just exits 0 and leaves the message untouched.
func runHook(args []string) {
	if len(args) < 1 {
		return
	}
	msgFile := args[0]
	source := ""
	if len(args) > 1 {
		source = args[1]
	}
	if skipSources[source] {
		return
	}

	svc, err := buildService("", "", 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ggit] %v\n", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), providerTimeout)
	defer cancel()

	fmt.Fprintf(os.Stderr, "[ggit] generating commit message with %s...\n", svc.ProviderName())
	msg, err := svc.Generate(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ggit] %v\n", err)
		return
	}
	if msg == "" {
		return
	}
	if err := svc.WriteToFile(msgFile, msg); err != nil {
		fmt.Fprintf(os.Stderr, "[ggit] %v\n", err)
		return
	}
	fmt.Fprintln(os.Stderr, "[ggit] suggestion written — edit or accept it in the editor.")
}

// runTerminal handles `ggit`, `ggit suggest`, and `ggit commit`.
func runTerminal(argv []string) {
	fs := flag.NewFlagSet("ggit", flag.ExitOnError)
	providerOverride := fs.String("provider", "", "provider to use (overrides GGIT_PROVIDER)")
	modelOverride := fs.String("model", "", "model to use (overrides the provider default)")
	maxDiff := fs.Int("max-diff", 0, "max diff characters to send")
	doCommit := fs.Bool("commit", false, "create the commit with the suggested message")
	var yes bool
	fs.BoolVar(&yes, "yes", false, "skip the confirmation prompt")
	fs.BoolVar(&yes, "y", false, "skip the confirmation prompt (shorthand)")
	_ = fs.Parse(argv)

	// Positional subcommand: `suggest` (default) or `commit`.
	if rest := fs.Args(); len(rest) > 0 {
		switch rest[0] {
		case "commit":
			*doCommit = true
		case "suggest":
			// default behavior
		default:
			fail(fmt.Sprintf("unknown command %q", rest[0]))
		}
	}

	svc, err := buildService(*providerOverride, *modelOverride, *maxDiff)
	if err != nil {
		fail(err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), providerTimeout)
	defer cancel()

	fmt.Fprintf(os.Stderr, "[ggit] generating commit message with %s...\n", svc.ProviderName())
	msg, err := svc.Generate(ctx)
	if err != nil {
		fail(err.Error())
	}
	if msg == "" {
		fail("nothing staged — run `git add` first")
	}

	if !*doCommit {
		fmt.Println(msg) // stdout only, so `git commit -m "$(ggit)"` works
		return
	}

	finalMsg := msg
	if !yes {
		var proceed bool
		finalMsg, proceed = confirm(msg)
		if !proceed {
			fmt.Fprintln(os.Stderr, "[ggit] cancelled.")
			return
		}
	}

	if err := svc.Commit(ctx, finalMsg); err != nil {
		fail(err.Error())
	}
}

// confirm shows the message and asks the user to accept, edit, or cancel.
func confirm(msg string) (final string, proceed bool) {
	fmt.Fprintf(os.Stderr, "\nSuggested commit message:\n\n    %s\n\n", msg)
	fmt.Fprint(os.Stderr, "[y] commit  [e] edit  [n] cancel: ")

	reader := bufio.NewReader(os.Stdin)
	ans, _ := reader.ReadString('\n')
	switch strings.TrimSpace(strings.ToLower(ans)) {
	case "y", "yes", "":
		return msg, true
	case "e", "edit":
		edited, err := editInEditor(msg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ggit] editor failed: %v\n", err)
			return msg, false
		}
		return edited, true
	default:
		return msg, false
	}
}

// editInEditor opens $EDITOR (default vi) on the message and returns the result
// with comment lines stripped.
func editInEditor(msg string) (string, error) {
	tmp, err := os.CreateTemp("", "ggit-msg-*.txt")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(msg + "\n"); err != nil {
		return "", err
	}
	tmp.Close()

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	cmd := exec.Command(editor, tmp.Name())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}

	out, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", err
	}
	var lines []string
	for _, l := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		lines = append(lines, l)
	}
	return strings.TrimSpace(strings.Join(lines, "\n")), nil
}

func fail(msg string) {
	fmt.Fprintf(os.Stderr, "[ggit] %s\n", msg)
	os.Exit(1)
}
