## Why

When the factory is asked for a Task's design, it can rightly write none: a decision is missing, or the Task is too big. Its
agent then says why, but only at the end of the log of one job. The issue says nothing, so it looks as if the factory is still
working, or never started. It happened on [loom#522](https://github.com/tunnel49/loom/issues/522) itself: on 2026-12-27 the
label `loom:active` was set at 01:28 UTC, and at 01:33
[the run](https://github.com/tunnel49/loom/actions/runs/52038155865) ended without a design. Its reasons were clear and useful,
and nobody was told.

Task: [loom#522](https://github.com/tunnel49/loom/issues/522), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

When the flow `propose` ends without a design for one of loom's issues, it comments there why, in the agent's own words, and
mentions whoever asked for the design. For that:

- the step `propose` hands the agent's reason out of the sandbox when the agent wrote nothing
- the flow knows who asked, also when a workflow started it for them
- a step that is given the issue's discussion is given this comment too, so that it knows what people answer to
- an answer below the comment starts the design again. The step `propose` then reads what was decided there, since
  [loom#710](https://github.com/tunnel49/loom/issues/710) gives it the discussion. Nobody has to copy the answer into the Task
  or set the label again

## The comments

With a reason:

```markdown
<!-- loom:no-design try: 0197f3c2-5b1e-7c40-9d3a-2f6b8e1a7c55 -->
@mona The factory wrote no design, and its agent says why ([run](https://github.com/tunnel49/loom/actions/runs/101)):

The Task takes two changes. I would split it like this: …
```

Without one, because the step broke down:

```markdown
<!-- loom:no-design try: 0197f3c2-5b1e-7c40-9d3a-2f6b8e1a7c55 -->
@mona The factory wrote no design: its step failed, and there is no reason from the agent. [The run](https://github.com/tunnel49/loom/actions/runs/101) shows what happened.
```

- The first line names the try, by the ID that Temporal gives the flow's run. By it the flow finds a comment that it has
  written already. The rest of the text isn't enough for that: another job can go on with the flow, and its address differs.
- `<!-- loom:no-design` counts only in a comment on one of loom's issues that `github-actions[bot]` was the last to write.
  Anyone can copy the mark. The comment is no answer: an answer begins with `<!-- loom:answer`.
- When nobody is known who asked, the text begins with "The factory".
- The agent's text is made harmless as in the answers to a discussion (`harmless` in `build/discuss.go`).

## Limits to hold to

- Who asked is `GITHUB_TRIGGERING_ACTOR`, the person who started the run of the flow's job, or ran it again. When that is an
  App, whose name ends in `[bot]`, it is the person named in `ASKED_BY`, which the job gets from the workflow that started it.
  When that is empty or an App's name too, nobody is mentioned.
- Who asked goes into the flow when it starts and stays with it. A job that finishes a flow which another job left mentions
  the one who asked for that flow, not its own starter. Who asked doesn't make it another flow: a job still takes an open flow
  for the same issue as the one it was asked for. A flow that was started before this change knows nobody, and still ends well.
- What the run page says of a flow that fails stays word for word. Only when the comment can't be written is something added.
- A flow that is cancelled writes no comment. Somebody stopped it on purpose, in Temporal, and a run that is stopped late may
  still have opened its pull request. A step's run that is cancelled on GitHub is a step that failed, and gets the comment.
- For an issue in another repository no comment is written, and nothing warns of it: the job's token can write to loom's
  issues only. The run page says there what it says today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-writing`: adds "The issue says why there is no design", "The comment mentions who asked and nobody else" and "One
  comment for one try". The requirements it has stay as they are.
- `step-result`: adds "A proposal that changes nothing hands on the reason".
- `issue-discussion`: adds "An answer to why there is no design starts the design again", and modifies "A round answers what
  isn't answered yet", which leaves room for it.
- `step-artifacts`: modifies "Every artifact is encrypted", which gets a fifth exception.
- `agent-sandbox`: modifies "Only what someone with Write in loom wrote in a discussion reaches an agent", which gets a second
  comment of the factory's.

## Impact

- `build/`, `internal/finalize`, `internal/prepare` and `docs/`. No App gets a new right: the job of `build.yaml` has
  `issues: write` in loom already.
- **The reason's way out.** The act job already hands the agent's report on, encrypted, beside an empty patch. The finalize job
  decrypts it and then fails, since the patch changes nothing. It now leaves the report in `UPLOAD_DIR` as `no-change.json`
  before it fails, `{"reason": "The Task takes two changes. …"}`, for the artifact `no-change`. That one isn't encrypted: the
  flow's job has no key, the text is meant for a public comment, and the act job's public log has it already.
- **In the flow.** `runStep` gives no run back when the step fails, and the flow needs that run's ID to read the artifact and
  to link it. A run without the artifact `no-change` handed on no reason, and nothing is gained by asking again.
- What `build/` has already: it writes a comment on an issue once, also when GitHub's reply is lost, reads an artifact of a
  run, and knows the address of its own job's run.
- The flow `task` runs `propose` within itself, so it comments in the same way. `propose` holds its repository's lock while it
  writes the comment, as in everything it does.
- **The discussion.** `internal/prepare/discussion.go` leaves out every comment by `github-actions[bot]` that isn't an answer.
  The instructions of the step `discuss` call what the factory wrote the agent's own earlier answers, the last of which names
  the comment up to which it had read. This comment names none, so the agent has to be told it in other words than an answer,
  such as "The factory wrote no design for this Task, and said why". The instructions then stay as they are.
- **Going on from an answer.** A comment on an active Task starts the flow `discuss` already. That flow takes no comment by
  `github-actions[bot]` without the mark of an answer for an answer, or for something to reply to, and that stays. What is new
  is where it goes on: it starts `build.yaml` on `main` with the flow `task`, the repository, the issue and `asked-by`, once and
  without trying again, as `build/` starts `sandbox.yaml` today. The job's token has `actions: write`. `FindPhase` in
  `build/task.go` says whether a design is due. The flow `task` waits for the repository's lock, so the flow `discuss` doesn't
  wait for it to end.
- Two answers in a row can start the flow `task` twice. The second finds the open pull request and starts nothing, or tries
  once more with both answers.
- **Built after [loom#710](https://github.com/tunnel49/loom/issues/710)** ([its pull
  request](https://github.com/tunnel49/loom/pull/872)). Without it the step wouldn't see the answer, and would write the same
  reason again.
- `build/` is a Go module of its own, so the mark is written down in both modules.

By hand, in `.github/workflows/`, since the factory can't change workflow files. The first comes before the pull request that
builds this is merged, since GitHub refuses an input that `build.yaml` doesn't have. Until the others are there, a flow that a
workflow started mentions nobody, and every comment is the one without a reason:

- `build.yaml`: an optional input `asked-by`, and `ASKED_BY: ${{ inputs.asked-by }}` in the job's `env`.
- `finalize.yaml`, after the step `check`: uploads `${{ runner.temp }}/upload/no-change.json` as the artifact `no-change`, with
  `if: failure() && steps.check.outcome == 'failure'`, `if-no-files-found: ignore` and `retention-days: 1`.
- `start-task.yaml`, in the step that starts the flow: `WHO: ${{ github.event.sender.login }}` in its `env`, and
  `-f "inputs[asked-by]=$WHO"` in the call. That is who set the label, commented or merged.

Not in this change: the flows `record`, `build` and `fix`; assignees on issues
([weave#81](https://github.com/tunnel49/weave/issues/81)); starting the first design from a discussion
([loom#711](https://github.com/tunnel49/loom/issues/711)); and a flow `task` that fails before it knows that a design is due,
such as for a Task that names no Change.
