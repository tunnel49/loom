## Context

`docs/sandbox.md` planned two containers with git: one records the workspace before the agent
starts, one compares after. The record would sit on the job's machine in between.

## Decisions

**One container, after the agent's, that compares two folders.** The act job builds the step's
view twice from the same commit and definition: once as the agent's workspace, and once in a
folder the agent never gets. The container mounts both read-only and keeps its repository in its
own `/tmp`. So no folder is ever writable by the container, and there is no record to protect.
Alternative: two containers sharing a writable repository folder on the machine, as first planned;
more to mount and a second start, for the same patch.

**Its image is Docker's official `buildpack-deps:trixie-scm`, pinned by digest.** It is Debian, as
the agent's image is, with git. It has no provenance from loom's image workflow, so its pinned
digest is what is trusted, as for the bases of the agent's image. It is public, so it needs no
login. Alternatives: git in the agent's image, which gives the agent a tool it doesn't need, and
an image of loom's own, which is one more to build, publish and pin.

**Root in the container, with one capability, `CAP_DAC_READ_SEARCH`.** It lets git read what the
agent made unreadable and nothing else: both folders are mounted read-only, and the job's machine
isn't visible.

## Risks / Trade-offs

- The repository is in memory (`/tmp`, 2 GB at most). An agent that writes more than that gets a
  failed step and no patch.
- The act job depends on Docker Hub. The image is pulled before the step's command, so a failed
  pull costs no agent run.
