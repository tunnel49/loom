# Loom

Loom is an AI factory: a GitHub issue goes in, a reviewed pull request comes out. This is its
control repo. Other repos call its workflows from `main`, so a mistake here reaches all of them.

## Three parts

- **The factory being built**: `cmd/`, `internal/`, `config/sandbox/`, `images/agent/`. It runs one
  agent step in a sandbox. Picture: `docs/factory-loop.md`; design: `docs/sandbox.md`.
- **The agents it replaces**: the workflows implement, fix, chat and merge, described in
  `docs/design.md` and `docs/agents.md`.
- **Setup of repos and planning**: `scripts/repo-setup.sh`, `scripts/planning.sh` and their
  workflows. Tackler (`tunnel49/tackler`) is taking this over, and repo-setup isn't run on existing
  repos any more. A new setting, label or ruleset belongs in Tackler, not here.

## What to know before changing something

- New code is Go; for script-like pipeline work, Deno (TypeScript) is preferred. Not Python or bash:
  what there is of those is left from before.
- Everything is public, Actions logs included.
- Go tests call the code in-process. No test calls the real GitHub, Google Cloud or model.
- Checks before a pull request: `go test ./...`, `tests/run.sh` and
  `npx -y @fission-ai/openspec@2.3.0 validate --all --strict`.
- GitHub starts scheduled workflows here only a few times a day, whatever the cron line says. What
  must happen soon starts from an event.
- A new GitHub App is described in `apps/<role>.json` and named `tunnel49-loom-<role>`.
  `scripts/app-setup.sh` accepts no other name, and finds out only once GitHub's one-time code is used.
- Checks are called check or validate, never judge or referee.

## Every workflow that runs an agent

- Its first step checks who started it (ADR 0007), and it never runs on `pull_request_target` or for
  a fork. claude-code-action's own write-access check stays on.
- One run per ticket (`concurrency:`), a limit on every job (`timeout-minutes:`) and on turns
  (`--max-turns`), and only the `permissions:` it needs.
- It opens pull requests with an App's token. ci doesn't start on what `GITHUB_TOKEN` opens.

## Where things are decided

- Behaviour: `openspec/specs/`. It changes only through an OpenSpec change (`openspec/changes/`).
- Choices and their reasons: `docs/decisions/`. A choice that gives something up gets a record, and
  what an outside source contributed goes in `docs/sources.md`.
- Issues, pull requests, file names: `docs/conventions.md`.
