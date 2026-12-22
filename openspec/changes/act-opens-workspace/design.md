## Context

Prepare and act are separate workflows, started by pushes to different files. Artifacts and job
outputs pass between the jobs of one run.

## Decisions

**One workflow, `sandbox.yaml`, with a job per role.** The design has a step run as three jobs that
pass artifacts (docs/sandbox.md), so they belong in one run; `verify` and `finalize` join the same
file. Alternatives: `prepare.yaml` and `act.yaml` as reusable workflows called by a third, which is
three files for what one shows whole; or act started by `workflow_run`, which has to fetch another
run's artifact and has no job output to check it against.

**The workspace is opened before the image is pulled.** Both must succeed; opening is the quicker
one and needs no registry login.

**Unpacking is confined to its folder by the file system calls (`os.Root`),** so the code needs no
check of names of its own.
