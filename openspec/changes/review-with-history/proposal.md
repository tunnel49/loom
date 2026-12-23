## Why

The step `review` is told what the implementing agent was told: the approved change, and nothing of how it came about.
Code that goes against something the Task's discussion settled, and the change doesn't say, passes it unseen.

Task: [loom#487](https://github.com/tunnel49/loom/issues/487), part of
[loom#169](https://github.com/tunnel49/loom/issues/169), which has the design of the reviewers.

## What Changes

- A step's definition can ask for the Task's discussion. Its agent is then told, after what it is told today, the Task's
  title and text and what people with Write in loom wrote there.
- A step `review-with-history` whose definition asks for it. For the rest it is the step `review`: the same question,
  model and files.
- What a review shows and hands on says whether its agent was given the discussion.

`review` and `implement` go on without the discussion, so there is a reviewer of each kind. The definition is
`config/sandbox/review-with-history.yaml`. Its instructions are those of `config/sandbox/review.yaml` word for word, with
this paragraph before the one that starts with "Hand back":

> Last below is the Task's discussion, which the agent that wrote the change never saw. Use it to tell what was intended, and what was turned down and why. It is also a finding when the commit goes against something settled there that the change doesn't mention. Where the discussion and the change differ, the change is what was approved.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: modifies "An issue can name the change to build", and adds "A step can be given its Task's discussion"
  and "Only what someone with Write in loom wrote in a discussion reaches an agent".
- `review-step`: adds "A second reviewer is given the discussion".
- `step-result`: modifies "Findings are checked and shown" and "A run hands on what its review counted".

## Impact

- `config/sandbox/`, `internal/definition`, `internal/prepare`, `internal/finalize`. A definition with a name it doesn't
  know is refused.
- It is built after `propose-changes`. The requirement of `agent-sandbox` modified here is written as that change leaves it.
- No workflow file changes. `sandbox.yaml` takes any step by its name, and finalize reads the step's definition from
  loom's `main`, so it knows from there whether the agent was given the discussion.
- What `issue.md` holds is what the agent is told, and the act job shows it in its log as it is. So the act job doesn't
  change.
- The prepare job's token has `contents: read` and `issues: read`. GraphQL gives a comment's last editor, as it does an
  issue's, and REST doesn't. It gives at most 100 comments at a time.
- `fix-own-pull-request` ([loom#459](https://github.com/tunnel49/loom/issues/459)) is built before this one. It reads comments
  with their last writer and that person's role too, so this uses the same code.
- `internal/prepare` already reads a user's role in loom. Asked for an App's user, GitHub answers with the role `none`.
- The build reads `block` and `soon` from `review.json` and passes over names it doesn't know.
- That a build runs this step is another change ([loom#488](https://github.com/tunnel49/loom/issues/488)). Until then
  nothing starts it, since steps are started only by a Temporal flow.
- Only the Task's own issue is read, not the one above it, nor any pull request.
- `docs/sandbox.md` and `docs/factory-loop.md`.
