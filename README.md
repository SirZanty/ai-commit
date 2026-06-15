# ggit

AI-powered [Conventional Commits](https://www.conventionalcommits.org/) message
generator. Reads your staged diff and suggests a commit message — either as a
[Lefthook](https://lefthook.dev) `prepare-commit-msg` hook or straight from the
terminal.

Written in Go (single static binary, no runtime dependencies). The original
Python version was rewritten for speed and easy distribution.

## Features

- **Strategy pattern** — one `Provider` interface, two families of channels:
  - **API-key providers:** `claude`, `openai`, `alibaba` (Qwen/DashScope), over plain HTTP.
  - **CLI-agent providers:** `agy` (Antigravity), `claude-cli`, `codex` — delegate to an agent CLI you already have configured.
  - Adding a provider = one case in [`internal/adapter/provider/registry.go`](internal/adapter/provider/registry.go).
- **Clean architecture** — `domain` → `usecase` → `adapter` → `cmd`, with the
  git access and providers behind ports.
- **Two run modes** — Lefthook hook and terminal.
- **Config from `.env`** — environment variables always win over `.env`.

## Install

```sh
go build -o ggit ./cmd/ggit
mv ggit ~/.local/bin/        # anywhere on your PATH
```

## Configure

Copy `.env.example` to `.env` and fill in what your chosen provider needs:

```sh
cp .env.example .env
```

| Variable              | Purpose                                              | Default                         |
| --------------------- | ---------------------------------------------------- | ------------------------------- |
| `GGIT_PROVIDER`       | `claude`/`openai`/`alibaba`/`agy`/`claude-cli`/`codex` | `agy`                         |
| `ANTHROPIC_API_KEY`   | key for the `claude` provider                        | —                               |
| `OPENAI_API_KEY`      | key for the `openai` provider                        | —                               |
| `DASHSCOPE_API_KEY`   | key for the `alibaba` provider                       | —                               |
| `CLAUDE_MODEL`        | model for `claude`                                   | `claude-haiku-4-5-20251001`     |
| `OPENAI_MODEL`        | model for `openai`                                   | `gpt-4o-mini`                   |
| `ALIBABA_MODEL`       | model for `alibaba`                                  | `qwen-turbo`                    |
| `AGY_BIN` / `CLAUDE_BIN` / `CODEX_BIN` | agent CLI paths                     | `agy` / `claude` / `codex`      |
| `AGENT_MODEL`         | optional `--model` passed to the agent CLI           | —                               |
| `GGIT_MAX_DIFF_CHARS` | max diff characters sent to the model                | `7000`                          |

`.env` is git-ignored — keep your keys there, not in version control.

## Use

### Terminal

```sh
ggit                       # print a suggested message
git commit -m "$(ggit)"    # commit with it directly
ggit commit                # generate, confirm ([y]/[e]dit/[n]), then commit
ggit commit --yes          # commit without confirmation
ggit --provider claude     # override the provider for one run
```

Flags: `--provider`, `--model`, `--max-diff`, `--commit`, `-y/--yes`.
Progress goes to stderr; the message goes to stdout, so `$(ggit)` stays clean.

### Lefthook hook

`lefthook.yml` wires `prepare-commit-msg` to `ggit hook {1} {2}`:

```sh
lefthook install
git add -A && git commit      # editor opens pre-filled with the suggestion
```

The hook never blocks a commit: on any error (no key, network failure, empty
diff, agent missing) it exits silently and leaves the message untouched.

## Layout

```
cmd/ggit/                       CLI: flag parsing + hook/terminal modes
internal/
  domain/                       Diff, Provider strategy + GitRepo port, prompt
  usecase/                      suggestion service (read diff → truncate → provider)
  adapter/
    git/                        GitRepo via `git` exec
    provider/
      registry.go               factory: provider name → strategy
      api/                      claude (Anthropic) + openai_compat (openai/alibaba)
      agent/                    agy / claude-cli / codex CLI runner
  config/                       .env + environment loading
```
