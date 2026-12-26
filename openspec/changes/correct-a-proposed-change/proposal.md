## Why

People read a proposed change on its pull request and write there what has to be different. No agent gets to read that. The step
`fix` goes on only with pull requests that the step `implement` opened, and `propose` can't be run again for a Task whose
pull request is open, since its branch is there. So somebody edits the proposal by hand, or corrects the Task, closes the pull
request, deletes its branch and has the change written again. What was said on the pull request is then lost, and the new
proposal can be wrong in the same way.

Task: [loom#807](https://github.com/tunnel49/loom/issues/807), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A step `correct` in the sandbox. It works on the newest commit of a pull request that the step `propose` opened. Its agent gets
  the proposed change and what people wrote about it, and its patch becomes one more commit on the same pull request.
- A flow `correct`, which someone with Write in loom starts with the form of `build.yaml`. It finds that pull request and
  runs the step on it.

It is a step of its own, and not `propose` started on its own pull request. The two agents are asked for different things: one
writes a change from a Task, the other puts what was agreed into a change that is there. One definition would have to tell each
of them about the other's work.

## The definition

`config/sandbox/correct.yaml` has `model: claude-opus-5-6`, and opens the same as `config/sandbox/propose.yaml` does today: `/` for
reading, and `/openspec/changes/` for change and in its policy. Its instructions are, word for word:

> The OpenSpec change below is proposed in this repository, and a person decides on it before it is built. Correct it by what is said about it after the change, in every file of its folder in `openspec/changes/` that this touches, `design.md` included.
>
> The change is then built by an agent that gets its proposal, specs and task list, and nothing of what was said. So write what was agreed into them, with its reason in the proposal, as if the change had been proposed that way.
>
> `openspec/config.yaml` has the repository's rules for changes.
>
> Leave alone what people haven't agreed on yet, and what takes another Task or a decision that `docs/decisions/` doesn't settle, and report it. Write nothing if that is all there is.
>
> Otherwise say in your report what you changed for each thing that was said, and what you left as it was and why.

## Capabilities

### New Capabilities

- `correct-step`: which pull request the correct step works on, what its agent is asked for and told, and what it can change.
- `change-correction`: the flow that has a proposed change corrected.

### Modified Capabilities

- `step-result`: modifies "A step on an issue ends in a pull request" and "Pushed only to the step's own branch", and adds "A
  correction goes to the proposal's pull request" and "A correction changes its own change alone".
- `agent-sandbox`: modifies "An issue can name the change to build", since the step `correct` stops when the issue names none.

## New sentences

The scenarios of `correct-step` run as tests. They need two sentences that `openspec/specs/glossary.md` lacks, both under "Before
the run":

- `the commit is the newest of the pull request that the step {} opened`: the factory's App has an open pull request to `main` for
  the issue, from a branch of that step, and it ends in this commit. Nobody has written on it, and none of its checks has failed.
  Without this sentence no pull request has the commit.
- `someone with Write commented {} on the pull request`: a comment with those words, from after the pull request's newest commit, by
  someone with Write in loom.

## Impact

- `config/sandbox/`, `internal/definition`, `internal/github`, `internal/prepare`, `internal/finalize`, `build/`,
  `docs/sandbox.md` and `docs/factory-loop.md`. No workflow file changes: `sandbox.yaml` takes any step by its name with a commit,
  and the form of `build.yaml` any flow in `build/`.
- The step `fix` and its flow do nearly all of this already, for a branch `implement/<issue>-…` where this one is
  `propose/<issue>-…`. The code is to be shared and not copied: `FactoryPullRequests` in `internal/github` and the one in
  `build/`, what `internal/prepare` reads of a pull request, and how `internal/finalize` adds a commit to one. For `fix`,
  nothing changes.
- What the agent is told of the pull request goes by the rules of `fix`, in the spec `fix-step`. So a comment from before the newest
  commit isn't told: what it asked for is in the proposal by then, or in the report as left alone. One that is written while
  the agent works also counts as older than its commit, and has to be written again. `docs/sandbox.md` is to say so.
- The prepare job hands on the name of the change that the issue names, encrypted, for every step but `propose`
  (`change.md.sealed`), and the act job passes it on unopened. Finalize archives a built change by it. For `correct` it
  is the folder that the patch has to stay in, and nothing is archived.
- The step approves and merges nothing. In every repository a push dismisses the approvals a pull request has
  (`dismiss_stale_reviews_on_push`), and `factory-merge` refuses a commit whose parent isn't on `main`, which a correction's never is.
- Once the pull request is merged, the Task is built as after any proposal: `start-task.yaml` goes by the pull request's author and
  its branch, and both stay.
- No reviewer runs, as after `propose`.
- The open change `fix-closes-its-threads` has the agent of `fix` answer the reviewers' threads. That stays with `fix`. The open
  change `add-sentences-with-a-proposal` lets `propose` add lines to the glossary. `correct` can't, and reports a sentence that
  a correction needs.

By hand, before the build: the two new sentences in `openspec/specs/glossary.md`, where no agent can write, and their
definitions beside the others in `internal/act`. The build adds a definition that is missing.

Not in this change:

- The page that reads the design aloud isn't recorded again when `design.md` is corrected. The pull request goes on linking
  the page of the design as it was first proposed. The recording is asked for in two steps of
  `.github/workflows/finalize.yaml` that run for `propose` only, and the factory's agents can't change a workflow file.
- Starting the flow from the answer in a discussion ([loom#806](https://github.com/tunnel49/loom/issues/806)). The flow needs the
  repository and the issue and nothing else, so such an answer can start it as it is.
