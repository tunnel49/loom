## Why

A choice that later changes have to follow gets a decision record, and the step `propose` writes no change that rests on
a choice without one. It says what has to be decided and stops. The decision is then settled on an issue, but the record
is written by hand, and until it is on `main` the work that rests on it waits.

Task: [loom#484](https://github.com/tunnel49/loom/issues/484), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A step `record` in the sandbox. It works on an issue whose text settles a decision, and writes that one record. Its
  agent reads the whole repository, and can change nothing but the decision records.
- Its pull request closes the issue: merging it makes the decision. The factory never merges it by itself.
- When the issue doesn't settle the choice, or settles several, nothing is written, and the agent's report says what is
  open.

The step's definition is `config/sandbox/record.yaml`. Its model is `claude-opus-5-6`, it opens the whole repository for
reading and `/docs/decisions/` for change, and its instructions are, word for word:

> Write the decision record for the decision that the issue below settles, in `docs/decisions/`, by the rules in its `README.md`. A person approves it, and merging it makes the decision.
>
> The record holds what the issue says. Leave out a reason, an option or evidence that the issue doesn't give, or say that there is none.
>
> Write nothing, and report what is open, if the issue doesn't settle the choice or settles more than one.
>
> Otherwise say in your report what you chose where the issue left something open.

## Capabilities

### New Capabilities

- `record-step`: what the record step's agent is asked for, what it sees, and what it can change.

### Modified Capabilities

- `step-result`: adds "A record's pull request makes the decision".
- `factory-merge`: adds "A decision record waits for a person".

## Impact

- `config/sandbox/`, `internal/finalize`, `internal/factorymerge` and `internal/definition`, which holds the name of the
  step `propose` today. No workflow file changes.
- The step is used only once a Temporal flow starts it. That is a change of its own
  ([loom#537](https://github.com/tunnel49/loom/issues/537)).
- The agent is given the issue's title and text as any step is for an issue that names no change. Comments aren't read, so
  the outcome of the discussion has to be in the text.
- A step's pull request already closes its issue, unless the step is `propose`. Only the title and the description of
  this one are new. `docs: ` fits the check `pr-title`, which wants the same headings as for every pull request.
- `docs/decisions/README.md` has the rules for a record and the list that each one gets a line in. A record that replaces
  an earlier one also changes that one's first line. All of it is under `docs/decisions/`.
- Two records written at the same time can get the same number. The person who approves the second sees it.
- An issue type for decisions is not part of this. The step takes any issue it is started on.
- `docs/sandbox.md` and `docs/factory-loop.md`.
