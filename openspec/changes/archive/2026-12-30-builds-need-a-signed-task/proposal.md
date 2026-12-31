## Why

People can approve a Task in [dialekt](https://github.com/tunnel49/dialekt) in a comment, and `approve-task.yaml` then signs a copy of its title
and text. Nothing asks for that copy yet. The factory builds a dialekt Task that nobody approved just as it builds one that somebody did,
and nowhere does it say which repositories are built without an approval. The jobs of a build don't have the signed copy either, so nothing they
do can go by the text that was approved.

Task: [loom#1111](https://github.com/tunnel49/loom/issues/1111), part of [loom#1109](https://github.com/tunnel49/loom/issues/1109).

## What Changes

- The Steps `implement` and `fix` and the reviewers start no agent for a Task without a signed copy that counts. The run page says why, in the
  words of the action that looks for the copy.
- A list in `config/` names the repositories that are still built without a signature. Every other one needs it.
- The job that runs the Flow and the job `prepare` of a Step have the signed copy at hand.
- The comment that `approve-task.yaml` keeps on a Task no longer says that an approval ends with the next edit.

## The list

`config/unsigned-repositories.yaml` is new:

```yaml
# The repositories, by their names in tunnel49, whose Tasks are built without a signed approval. Every other one needs it, also a
# new or a misspelt one (spec signed-builds). Take a repository off once its Tasks are approved and signed.
repositories:
  - loom
  - loom-e2e
  - loom-template
  - starling
  - tackler
  - temple
  - weave
```

Both jobs read it from their checkout of loom's `main`, never from the commit that a Step works on.

## The action

`.github/actions/signed-task` finds the newest signed copy and checks it. This Change uses it and doesn't change it.

- **Inputs:** `repository` (such as `tunnel49/dialekt`), `number`, and `token`, which stays at its default, the job's own.
  [Tried on 2026-12-29](https://github.com/tunnel49/loom/actions/runs/52631016948): a job in loom can read the signed copies of dialekt, which is
  public, with it.
- **Outputs:** `file` (the path of the Task's text), `change` (the path of the artifact `Change`, or empty) and `title`.
- **It accepts** only what `approve-task.yaml` on loom's `main` signed, and only an admin's or a maintainer's approval. Otherwise it ends with
  exit code 1 and a message on the run's page, such as "tunnel49/dialekt#94 isn't signed: nobody has approved it yet".
- **It never reads the Task itself,** so an edit after the approval makes no difference to it.
- **Its job needs** `attestations: read` and `contents: read`.
- **It puts loom's version of Go first on the `PATH`.** The rest of each job still has to run with the Go version that the job sets up for itself.

## Limits to hold to

- A job looks for the signed copy before it signs in to Google Cloud.
- What an agent is told doesn't change here, and neither does what the Flows read from the issue. So neither the comment on a Task nor the header
  of `approve-task.yaml` may say that the agent is given the approved text. What they can say is that a build goes by the last approval, also after
  an edit.
- The rule that whoever wrote the issue last has Write in loom stays, for signed Tasks too.

## Capabilities

### New Capabilities

- `signed-builds`

### Modified Capabilities

- `change-build`

## Impact

- `.github/workflows/build.yaml`, `sandbox.yaml` and `approve-task.yaml`, `config/unsigned-repositories.yaml`, the code that reads it, and `docs/`.
- **Built by a person or a Claude session,** since half of it is workflow files, which the factory's agents can't change. Merging this proposal
  starts a build by the factory if the Task has the label `loom:active`, so the label comes off first.
- **Built only once** the action ([loom PR 1106](https://github.com/tunnel49/loom/pull/1106)) and the rewritten comment on a Task
  ([loom PR 1108](https://github.com/tunnel49/loom/pull/1108)) are on `main`. The comment is changed from that version.
- **Before the merge, by hand:** compare the list with the organization's repositories, and add any other that has Tasks. One that was forgotten
  isn't built until it is added. Merge while no Flow is open for dialekt, since its next Step would be refused if its Task isn't signed. Decision
  record 0007 says that Write in loom is enough for the sandbox's Steps, and gets a line on this exception.
- **After the merge, by hand:** start a build for a dialekt Task that nobody approved, for an approved one, for that one again after a box on it was
  ticked, and for a Task in loom-e2e. The first ends before any agent starts and says that the Task isn't signed. The others get past the check.

Not in this Change: giving the agent the approved text, private repositories, and the agents that run without a Flow (`implement.yaml`, `fix.yaml`
and `chat.yaml`).
