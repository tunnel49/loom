# A build runs in the build workflow that its starter names

**Decided:** whoever starts a build can name an entry of `config/build-workflows.yaml`. `implement` then runs in that
workflow's sandbox, whatever the issue's text says. While none is named, `## Code` in the issue decides, as before.

**For your Change**
- The choice is made for each build, in the flow `build` and in `task` when it builds. It is no part of the Task: it isn't
  written into the issue, approved or signed.
- A name that isn't in the file starts no Step. The build fails, and says what was asked for and what there is.
- A build that a lost job left open keeps the workflow it was started with.
- Reviews and all other Steps run in no such sandbox, as before. `fix` follows `## Code` today, and the issue doesn't
  mention it.

**Turned down**
- Naming a sandbox: a workflow's sandbox can change without anyone choosing differently.
- A list of allowed workflows for each repository: a wrong choice wastes one run, and the Step's definition and the review
  still limit what gets in ([0027](../0027-allow-lists-not-block-lists/adr.md)).
- One setup per repository, as GitHub's Copilot agent has: one repository can hold several codebases.
- Temporal's task queues: here they serve to find a repository's open flow.

**Look again when** a wrong choice can do more than waste one run.

**Evidence:** 2026-12-30. Not tried. [loom#1185](https://github.com/tunnel49/loom/issues/1185) says how other tools choose.
