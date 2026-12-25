# A person sees the factory's workflows before they run

**Decided:** no workflow that the factory wrote or changed runs before a person has looked at it. This holds
for now and for the mid term, because workflow files are sensitive. It is meant to be loosened with trust.

**For your change**
- `.github/` stays closed to the agent until GitHub itself stops such a run. That is to be tried first
  ([loom#518](https://github.com/tunnel49/loom/issues/518)).
- Until then, split a change that needs workflow lines: the factory builds the code, and a person or a Claude
  session writes the lines.
- The factory's merging workflow keeps refusing changes to `.github/`.

**Turned down**
- Opening `.github/` once the Claude token has left GitHub: GitHub runs a branch's own workflows before anyone
  has approved them, and those could still start loom's workflows on `main`.

**Look again when** both hold: a trial showed that a workflow on an unapproved branch reaches no secret and
starts nothing on `main`, and 20 of the factory's pull requests with workflow changes were merged without a
person finding a problem that the factory's own reviewers had missed.

**Evidence:** 2026-12-23,
[what a branch's workflow can reach, and the options](https://github.com/tunnel49/loom/issues/462#issuecomment-8006761812),
from GitHub's documentation and loom's code. No run was made to try it.
