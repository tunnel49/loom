## Why

A step's policy says which files the agent may change. It can't say what may change inside one, so a file is either
closed or open to any change. The agent that builds a change ought to tick what it did in the change's `tasks.md`, and
to change nothing else there. Without a way to hold it to that, the file stays closed: in every run so far that named a
change, the agent was told its tasks and could not tick them, and a person would have to do it without having done the
work.

Task: [loom#565](https://github.com/tunnel49/loom/issues/565), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- A step's definition can hold `checks`: the facts that they need, and rules over those facts, each with a message.
- Rules are written in [CEL](https://cel.dev/), a small language for conditions without side effects.
- There is one kind of fact to start with: the lines of the changed files before and after the step.
- Finalize runs the rules after the policy. When one fails, the whole patch is rejected, and the run page shows the
  messages of all that failed.
- No step gets a rule in this change.

## Capabilities

### New Capabilities

- `step-checks`: adds "A step's definition can hold rules for its result", "Rules see the changed files' lines", "A
  rule that doesn't pass rejects the patch" and "Checks come after the policy". They replace what the change
  `add-agent-sandbox` had on this.

### Modified Capabilities

None.

## Impact

- `internal/definition`, `internal/finalize` and the package `internal/checks`, which so far only imports CEL so that it
  is in `go.mod`.
- The module is `cel.dev/cel-go`, with its packages `cel` and `ext`. The older `github.com/google/cel-go` only forwards to
  it, and isn't used. Rules have CEL's standard functions and its extensions for strings, sets and comprehensions with
  two variables (`ext.Strings`, `ext.Sets`, `ext.TwoVarComprehensions`).
- In a definition it looks like this. `lines` is the collector, the code that gathers one kind of fact, and `of` has
  patterns in the form that `policy.allow` has. This rule lets a box be ticked and nothing else:

  ```yaml
  checks:
    collect:
      lines: {of: ["/openspec/changes/*/tasks.md"]}
    rules:
      - rule: >-
          before.lines.all(path, old, path in after.lines && after.lines[path].size() == old.size()
          && old.all(i, line, after.lines[path][i] in [line, line.replace("- [ ] ", "- [x] ", 1)]))
          && after.lines.all(path, path in before.lines)
        message: in a task list, only ticking a box is allowed
  ```

- `before.lines` and `after.lines` have the changed files that `of` matches, each as its path and the list of its
  lines. An added file is only in `after.lines`, and a deleted one only in `before.lines`.
- The definition is read from loom's `main` as before, so a patch can't change the rules it is checked by.
- The change `add-agent-sandbox` keeps the facts that need code to be run (tests, coverage, mutants) and the job for
  them. None of that is part of this.
- `docs/sandbox.md` describes all of it as a design. It is to say which part is built.
