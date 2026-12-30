## Why

In a repository whose Tasks are signed, such as [dialekt](https://github.com/tunnel49/dialekt), the agents are told a Task as an admin or a maintainer
approved it. But the flows `build` and `fix` still take the kind of code, the line under `## Code`, from the issue as it is at that moment, and that
line decides in which sandbox the agent works: with which image, which files it sees and which it may change. So an edit that nobody approved
can put the agent of an approved Task in another sandbox. The job that runs the flow has the approved text already, and nothing in it reads that text.

Task: [loom#1113](https://github.com/tunnel49/loom/issues/1113), part of [loom#1109](https://github.com/tunnel49/loom/issues/1109).

## What Changes

- For a Task that needs a signed copy, `build` and `fix` pick the sandbox by the approved text, also when the flow `task` does the build.
- A flow keeps to the approved text that it was started with, whichever job finishes it.
- Without a signed copy, such a flow stops before it starts a Step, and says so. Until now `task` started the Step `implement`, whose job
  `prepare` then failed.
- Where no signature is needed, the kind is read from the issue as before.

## What the job gets

The job that runs a flow (`build/cmd/build`) gets two more environment variables, which `cmd/prepare` has under the same names:

| Name | Value |
|---|---|
| `SIGNATURE_NEEDED` | `true` or `false`: what `cmd/needs-signature` found for the job's own flow and repository |
| `SIGNED_FILE` | the path of a file with the approved text of the job's own Task; empty when no copy is needed, or when the flow `task` was started without one |

Both are about the Task that the job was started for. The same job can first finish a flow that a lost job left for another Task, whose file was on
another machine. So what a flow needs of the two has to be part of the flow from its start.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `signed-builds`
- `change-build`

## Limits to hold to

- The flows go by `SIGNATURE_NEEDED` alone. Nothing in `build/` looks up which repositories need a signature, since that is about to be kept elsewhere.
- No file in `.github/` changes here.
- Existing tests that run a flow may have to say that no signature is needed. What they assert stays.

## Impact

- `build/`, the comment in `config/build-workflows.yaml`, and `docs/`. No new dependency.
- **By a person, before the pull request that builds this is merged:** these lines in `.github/workflows/build.yaml`, in the `env` of the step "Run the
  flow". Until then nothing reads them. Without them every `build` and `fix` in every repository stops after the merge, and says why.

  ```yaml
  SIGNATURE_NEEDED: ${{ steps.signature.outputs.needed }}
  SIGNED_FILE: ${{ steps.signed.outputs.file }}
  ```

- **By a person, with the merge:** the header of `build.yaml` and the comment above its step "Get the signed copy of the Task" say that a build
  without a copy stops in its Step. From now on the flow stops before it.
- **Merged while no `build`, `fix` or `task` is open in Temporal,** in any repository. One from before wasn't told whether its Task needs a signature.
- **After the merge, by hand:** build a dialekt Task that was approved with `rust` under `## Code`, after that line was changed on the issue. Its Step
  `implement` runs in the sandbox `rust`. A build in loom-e2e goes on as before.

Not in this Change: what else the flows read from the issue, such as the name under `## Change` by which `task` finds out what is due.
