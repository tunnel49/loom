## Context

An implement step is a definition: instructions, what its agent may read and what it may change. The
issue's text follows the instructions ([loom#355](https://github.com/tunnel49/loom/issues/355)).

## Goals / Non-Goals

**Goals:** the smallest definition that builds one scenario in loom-e2e.

**Non-Goals:** instructions that every step shares; repositories in another language or with another layout; choosing the model per step.

## Decisions

1. **The scenario comes in the issue, and the agent can't change `openspec/`.** The scenario is given
   before the step starts and no later step edits it (docs/factory-loop.md).
2. **The step's instructions say only what this step is for.** How every agent that writes code should
   work is the same for the steps to come, and gets a place of its own in a change of its own.
3. **`cmd/` and `internal/` are opened by name.** A definition can't make every path writable, and
   these are where a Go repository of ours has its code and tests.
4. **The act job's limit is 30 minutes.** The agent may take 60 turns, and a cold `go test` takes about
   half a minute each time. The sign-in to Google Cloud, made before the agent starts and used after
   it to encrypt the patch, is good for an hour, so the limit stays well below that.

## Risks / Trade-offs

- The agent can only add files to a folder that already holds a writable file, so it can't make a new
  package under `internal/`. → Enough for loom-e2e's one package; a scenario that needs a new one
  needs a change to the workspace first.
