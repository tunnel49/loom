# Instructions for agents are written to cases, and checked on them

**Decided:** behaviour cases are the specification of an agent's instructions, chosen before the text is written
([0017](../0017-instructions-from-a-specification/adr.md)). Golden cases show what a change to the text changed.

**For your change**
- A **behaviour case** is a situation and what the agent must be seen to do in it. Run it several times, since
  agents vary: one failure fails it, and one success doesn't pass it.
- A **golden case** is a saved input with an output we were content with. When the output changes, that is a signal
  for the reviewer to think about, not a failure. Compare what matters in it, not the wording.
- Start with few cases. They needn't be complete: a regression seen in real use becomes a new one.
- Removing a line takes a case that would notice ([0037](../0037-removing-an-instruction-takes-a-case/adr.md)).
- Which of two versions is better is still compared on real work ([0018](../0018-compare-on-real-work/adr.md)).

**Turned down**
- A complete set of cases up front: we watch for regressions instead.

**Look again when** regressions keep getting through, or instructions get versions. A changed golden case then
likely means a new version, since what an agent answers is its interface.

**Evidence:** 2026-12-23, a choice of principle. Nothing has been tried yet. The governance reviewer
([#489](https://github.com/tunnel49/loom/issues/489)) is the first to be written this way.
