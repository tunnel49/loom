## Context

An agent step differs from the next one in what its agent is told and what it may open. The second is
the step's definition, read only from loom's `main`, encrypted and handed on by prepare.

## Goals / Non-Goals

**Goals:** a real agent for any step, and a log that shows what it did.

**Non-Goals:** choosing the model or the system prompt per step.

## Decisions

1. **The instructions are a field of the definition, `instructions`.** The definition already comes
   from loom's `main` and already reaches act. A file of their own beside it would need the same
   way there, built a second time.
2. **Claude Code gets four tools: Bash, Edit, Read and Write.** Its others start other agents, plan
   later runs or need the web, which don't work in the sandbox or aren't wanted. This is not a
   protection; the container is.
3. **The log gets every step of the agent (`--output-format stream-json`),** a JSON object per line,
   not only its last message. That is harder to read, but without it a run that went wrong can't be
   understood. In this mode Claude Code 2.1.352 sends one more beta value,
   `thinking-display-updates-2026-08-18`, so the model proxy's list gets it. It was found by running
   the pinned version against a stand-in for Anthropic.
4. **The model is `sonnet` and the limit 60 turns, for every step.** 60 is what the implement agent
   has today.
5. **Claude Code's own system prompt stays for now.** Replacing it is one option (`--system-prompt`),
   for the experiments of [loom#305](https://github.com/tunnel49/loom/issues/305).

## Risks / Trade-offs

- A new version of Claude Code may send another beta value, which the proxy refuses. → A test runs
  the pinned version through the real proxy, so the pull request that pins it fails.
