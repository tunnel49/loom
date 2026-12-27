## Why

Tasks are filed by hand today, by a Claude session or a person, and nobody sees what of the Story was lost on the way.
[loom#855](https://github.com/tunnel49/loom/issues/855) had no Story that it served, and its design tied each repository to one
language, though it had been said that only a Task has one. When the factory makes the Tasks from the Story itself, each says
what it gives the Story and carries the Story's limits, and what the Story leaves open is asked and not guessed.

Task: [loom#473](https://github.com/tunnel49/loom/issues/473), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A flow `split` in `build/` takes one open Story of loom's with the label `loom:active`, runs the new step `split` on it, files the
  Tasks that the step hands back, and writes one comment on the Story: links to those Tasks, and the list of what is unclear.
- The step's agent reads the Story, its sub-issues and the whole repository, and changes nothing. It hands back at most five Tasks
  and what is unclear. That is a fourth kind of result, beside a patch, findings and an answer.
- The Story's title, text and labels are never changed. A filed Task gets no label, so nothing starts on it by itself.

## The step

`config/sandbox/split.yaml` has `model: claude-opus-5-6`, `sub-issues: true`, `result: tasks` and `readable: ["/"]`, and opens nothing for
writing. `sub-issues` is a new field of a definition, beside `discussion`. The instructions are, word for word:

> Split the Story below into the Tasks that give people what it promises. Each Task is then designed and built on its own.
>
> Hand back at most five Tasks, what has to be done first at the top, and a list of what is unclear. The Story's sub-issues, open and closed, are told after it. Hand back only what they don't cover, and nothing that was closed as not planned.
>
> A Task is exactly one change in this repository. It is small enough to review in one go and leaves the repository working. Someone who has read neither the Story nor the other Tasks understands it:
> - title: what is true once it is done
> - gives: what people get from it of what the Story is for
> - must_hold: what has to be true of the result, and not how to get there. Every limit that the Story sets is in each Task that it holds for
> - done_when: what someone can look at to see that it is done
> - change: a name for its OpenSpec change, in lower case with hyphens, that no sub-issue and nothing in `openspec/changes/` has yet
> - after: the names of the changes that have to be done before it, from your list or the sub-issues
>
> Don't guess. List as unclear, each with what you suggest and why:
> - a question whose answer would change the Tasks
> - a choice that nobody has made and that later work has to follow. `docs/decisions/README.md` lists those that are made
> - that the Story doesn't say what is gained, or by whom
> - work that the Story needs in another repository
>
> Leave out every Task that rests on something unclear, even if none is left.

`config/sandbox/prompt-tasks.md` is the prompt of a step whose result is Tasks, word for word:

> You carry out one step of a software factory: splitting a Story into Tasks. The message you get holds the Story and its sub-issues. You have no network, so links can't be opened.
>
> You work in a copy of the repository that you can read and not change. You can run things there, and `/tmp` is yours to write in. When you finish, the factory takes the Tasks and the list that you hand back, and nothing else you write. It files the Tasks as GitHub issues and writes the list in a comment on the Story. Nobody can answer questions while you work.
>
> A good result looks like this:
>
> - Every Task can be traced to the Story, and nothing that the Story asks for is dropped without a word.
> - What it says about the repository is true. You looked it up.
> - It is in plain language, and short.

The agent hands back an object with two lists, both required. Each may be empty, no text in them may be, and other names are refused.
`after` may be an empty list.

```json
{
  "tasks": [{
    "title": "Words in a file are counted",
    "gives": "Writers see how long a text is without opening an editor.",
    "must_hold": ["Empty lines don't count."],
    "done_when": ["Counting a file of three words prints 3."],
    "change": "count-words",
    "after": []
  }],
  "unclear": [{"question": "What about a missing file?", "suggestion": "Fail and name it, as the other commands do."}]
}
```

Finalize checks it and leaves the same object as `tasks.json` in `UPLOAD_DIR`, for the run's artifact `tasks`.

## What GitHub gets

A Task's text. "Before it" is left out when nothing comes before it:

```markdown
**What it gives the Story:** Writers see how long a text is without opening an editor.

## Change
count-words

## What must hold
- Empty lines don't count.

## Before it
- #481

## Done when
- [ ] Counting a file of three words prints 3.

_Part of #471. The factory's agent wrote this from the Story ([run](https://github.com/tunnel49/loom/actions/runs/101))._

<!-- loom:task story: 471 change: count-words after: 481 -->
```

The comment on the Story. A part that is empty is left out with its heading, but without a Task the first part says "No Task was filed.":

```markdown
**The factory's agent split this Story into Tasks.** ([run](https://github.com/tunnel49/loom/actions/runs/101))

**Tasks**
- #482

**What is unclear**
1. What about a missing file?
   I suggest: Fail and name it, as the other commands do.
```

The agent's words in both are made harmless as in the answers of the flow `discuss` (`harmless` and `oneLine` in `build/discuss.go`). So
they can't add a heading `## Change` or a mark either. A Task's title is put in as it is: GitHub reads no markup there.

## Nothing is filed twice

- **The mark** that ends a Task's text names its Story, its change and the numbers of the issues that block it, without
  `after:` when none does. It counts only on an issue of loom's that `github-actions[bot]` opened.
- **In this order for each Task:** file the issue, set what blocks it, and last make it a sub-issue of the Story. So an issue with the
  mark that has no parent is one that wasn't finished.
- **A start first finishes those** of its Story, from what their marks say, and only then runs the step, whose agent so sees them.
  They are in the comment too.
- **Before filing on a second try,** the flow looks for an issue with the mark of that Story and change, and goes on with it.
- **A change's name is used once.** The flow refuses a Task whose change a sub-issue of the Story names already, or that `main` has in
  `openspec/changes/` or its archive. A Task whose change is in the archive would count as built.

The flow holds the repository's lock as every flow but `discuss` does, so two starts for one Story never overlap.

## Capabilities

### New Capabilities

- `split-step`: what the split step's agent is asked for, and that it changes nothing.
- `story-split`: when the flow `split` runs, what it files and writes, and what keeps it from filing something twice.

### Modified Capabilities

- `agent-sandbox`: adds "A step can be given its issue's sub-issues", and modifies "Every step's agent gets loom's prompt".
- `step-result`: adds "Tasks are checked, shown and handed on".
- `step-artifacts`: modifies "Every artifact is encrypted".

## New sentences

None. The scenarios of `split-step` run as tests with the sentences that the glossary has. Their definitions are in the tests of
`internal/act`. There, an agent that is asked for Tasks hands back two empty lists, and the issue has no sub-issues.

## Impact

- `build/`, `config/sandbox/`, `internal/definition`, `internal/prepare`, `internal/act`, `internal/finalize`, a small package for the
  form of the result beside `internal/answer`, `docs/sandbox.md` and `docs/factory-loop.md`. No App gets a new right.
- The step gets what the step `discuss` gets: the tools Bash and Read, the form by `--json-schema`, another model after a refusal, and no
  report. In `finalize.yaml` every sign-in as the App asks for `patch` or `findings`, so with Tasks the job gets no token that can write.
- `build/` is a Go module of its own and can't import `internal/`. It has copies already of how a change is named (`changeNamed`,
  `changeName` and `archived` in `build/task.go`).
- What the specs `change-build` and `runs-in-grafana` say of every flow holds for this one: the lock, the step's 2 hours, and a span in
  Grafana. Like the flow `propose`, it doesn't wait for Claude's limit.
- A Story whose text has a heading `## Change` stops in the prepare job or is told that change, as any issue is. Only Tasks name one.
- GitHub's API, all with the job's own token, which has `issues: write` in loom and nowhere else. Tried with such a token on
  2026-12-27: the type, the sub-issue and what blocks an issue. Sub-issues and blocked-by take the other issue's `id`, not its number.
  - `POST /repos/tunnel49/loom/issues` with `title`, `body` and `"type": "Task"` answers with `id`, `number` and `html_url`.
  - `POST /repos/tunnel49/loom/issues/<number>/dependencies/blocked_by` with `{"issue_id": <id>}`, and `GET` on the same path.
  - `POST /repos/tunnel49/loom/issues/<Story>/sub_issues` with `{"sub_issue_id": <id>}`, and `GET` on the same path, with `per_page=100`:
    GitHub allows an issue at most 100. Whether doing either `POST` twice is refused wasn't tried, so a second try looks first.
  - `GET /repos/tunnel49/loom/issues/<number>/parent` answers 404 when there is none.
  - `GET /repos/tunnel49/loom/issues?creator=github-actions%5Bbot%5D&state=all&per_page=100&page=<n>` lists what the factory opened, pull
    requests included. Not tried by us.
  - In GraphQL, for the prepare job: `subIssues(first: 100)` of an issue gives issues, with `number`, `state`, `stateReason`,
    `repository { nameWithOwner }` and the fields that `issueQuery` in `internal/prepare/issue.go` asks for. Not tried by us. A bot's
    login has no `[bot]` there: `github-actions`, with the `__typename` `Bot`.

By hand, after this, in `.github/workflows/`:

- `finalize.yaml` uploads `UPLOAD_DIR` as the artifact `tasks` when the check's output `result` is `tasks`, as it does for `answer`. Without
  it, every run of the flow fails after its step and files nothing.
- `sandbox.yaml` names the new package in its list of paths.

Until the label starts the flow, which is a later change by hand in `start-task.yaml`, someone starts it from the form of `build.yaml` with
the flow `split`, the repository `loom` and the Story's number. That form needs no change.

Not in this change: Bugs, ideas or anything else than a Story as what goes in, the Story's comments, correcting a filed Task, and Tasks
in other repositories.
