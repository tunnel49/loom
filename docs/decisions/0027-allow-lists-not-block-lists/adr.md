# The sandbox is guarded by allow-lists, not by block lists

**Decided:** what a step may do is a narrow allow-list in its definition. That list, the sandbox and the
review of the pull request are the gate. Nothing is guarded by a list of what is forbidden.

**For your change**
- Add a guard only where one failure is enough to do harm. A threat that needs a faulty pipeline, a faulty
  definition, a hostile agent and a reviewer who misses it, all at once, gets no code.
- Before you add a guard that a security review asks for, read
  [what was left out on purpose](../../sandbox.md#left-out-on-purpose). The model proxy
  grew back that way after it had been cut down.
- What a step costs is bounded by its time limit and number of turns, not by the model proxy.

**Turned down**
- Protected file names, refusing hidden characters or links, and a proxy that parses and rebuilds every
  request: such lists never end, and each guarded against several failures at once.

**Look again when** the factory merges changes that no person reviewed, since the review is part of the gate
([weave#38](https://github.com/tunnel49/weave/issues/38)).

**Evidence:** 2026-12-17,
[the twelve guards and why each went](https://github.com/tunnel49/loom/issues/206#issuecomment-7823271222).
