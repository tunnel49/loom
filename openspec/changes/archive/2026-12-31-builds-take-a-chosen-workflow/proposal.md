## Why

A build's sandbox is decided by the Task's text alone: the flow reads the kind of code under `## Code` and takes the build
workflow that has it. So whoever starts a build can't choose. To have a Task built with other tools they have to edit it, and
the edit then holds for every later build too. The flow reads the issue as it is at that moment, also where the Task was approved
and signed. An edit that nobody approved can therefore change the sandbox that an approved Task is built in.

Which tools a build gets is a choice about that build, and not about what the Task asks for. So the one who starts it can make it.

Task: [loom#1185](https://github.com/tunnel49/loom/issues/1185), part of
[loom#1175](https://github.com/tunnel49/loom/issues/1175).

## What Changes

- The job that runs a flow takes the name of a build workflow from `WORKFLOW` in its environment. The flow `build` then runs
  `implement` in that workflow's sandbox, and so does the flow `task` when a build is due.
- When `WORKFLOW` is empty or isn't set, no workflow is named, and `## Code` decides as it does today. That lasts only until every way
  to start a build has somebody who chooses; [loom#1190](https://github.com/tunnel49/loom/issues/1190) then removes `## Code`.

## How it works

- A name is an entry of `config/build-workflows.yaml`, today `go` or `rust`, and not a sandbox. Which sandbox a workflow has
  can then change without anyone choosing differently.
- The name goes into the flow when it starts and stays with it.
- A job with a name that isn't there still finishes a build that a lost job left first, as the requirement "A build survives the
  job that runs it" says of every job.
- A build or a `task` that is open in Temporal when this is merged has no name. It goes on by `## Code`, with the same Activities
  in the same order, and counts as one for which none was named.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`

## Impact

- `build/`, the comment at the top of `config/build-workflows.yaml`, `docs/sandbox.md` and `docs/design.md`.
- Nothing in `.github/` changes here. The field in the form of `build.yaml`, and the line that hands it to the job as `WORKFLOW`,
  are a Task of their own, which a person or a Claude session does. Until then nobody can name a workflow, and nothing looks different.

Not here:

- A list of the workflows that a repository allows. A wrong choice wastes one run, and the step's definition and the review of
  the pull request still limit what gets in.
- A named workflow for the flow `fix`. It goes by `## Code` as today, also for a pull request whose build had a workflow named.
