@FACTORY.md

# Working on Loom outside the factory

The lines above are all that the factory's own agents get. What follows is for everyone else.

## The rest of the repo

- How it all works now: `docs/design.md`. A pull request that changes the design updates it.
- `config/sandbox/` and `images/agent/` belong to the sandbox too. Design: `docs/sandbox.md`.
- The workflows implement, fix, chat and merge are the agents that the sandbox replaces, described in
  `docs/agents.md`.
- `scripts/repo-setup.sh`, `scripts/planning.sh` and their workflows set up repos and planning. Tackler
  (`tunnel49/tackler`) is taking this over, and repo-setup isn't run on existing repos any more. A new
  setting, label or ruleset belongs in Tackler, not here.

## What to know before changing something

- New code is Go; for script-like pipeline work, Deno (TypeScript) is preferred. Not Python or bash:
  what there is of those is left from before.
- Checks before a pull request, beside the Go ones: `tests/run.sh` and
  `scripts/openspec.sh validate --all --strict`.
- GitHub starts scheduled workflows here only a few times a day, whatever the cron line says. What
  must happen soon starts from an event.
- A new GitHub App is described in `apps/<role>.json` and named `tunnel49-loom-<role>`.
  `scripts/app-setup.sh` accepts no other name, and finds out only once GitHub's one-time code is used.

## Every workflow that runs an agent

- Its first step checks who started it (ADR 0007), and it never runs on `pull_request_target` or for
  a fork. claude-code-action's own write-access check stays on.
- One run per ticket (`concurrency:`), a limit on every job (`timeout-minutes:`) and on turns
  (`--max-turns`), and only the `permissions:` it needs.
- It opens pull requests with an App's token. ci doesn't start on what `GITHUB_TOKEN` opens.

## Where things are decided

- Behaviour: `openspec/specs/`. It changes only through an OpenSpec Change (`openspec/changes/`), built
  as `openspec/config.yaml` says.
- Choices and their reasons: `docs/decisions/README.md` lists them by when they apply. Read the list when
  you design a Change; it also says how to write a record.
- Issues, pull requests, file names: `docs/conventions.md`.
