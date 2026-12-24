# A lock in Temporal keeps a repo to one build at a time

**Decided:** A build's Workflow ID names its repo and issue, such as `loom#555`. While it runs, it holds a lock:
a small child workflow whose ID names the repo alone. Temporal never has two open workflows with one ID, so it
refuses a second lock, however the second build was started. This replaces the point of
[0022](../0022-temporal-runs-the-factory/adr.md) that the Workflow ID is the repo's name.

**For your change**
- Another workflow that must be alone in a repo takes the same lock. It doesn't use its own name as one.
- Don't rely on GitHub's concurrency group for this. It only makes runs wait their turn.
- The lock is freed when the build ends, also when the build is terminated.

**Turned down**
- The repo as the build's ID: a name that is also a lock can't say what the build is for.
- GitHub's concurrency group alone: it holds only for what starts through that one workflow.
- One long-lived workflow per repo that runs its builds in turn: it needs a Worker that is always running, and
  ours lives only as long as a build.

**Look again when** a Worker runs all the time. A queue per repo is then the simpler way.

**Evidence:** 2026-12-24. [Temporal's guide to locks](https://docs.temporal.io/guides/lock-shared-resources) builds
them this way. Not tried here yet: that each build then shows as two entries in the list, and what the second costs.
