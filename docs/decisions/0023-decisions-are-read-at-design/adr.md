A record now gets a pull request of its own, before the proposal: [0034](../0034-one-thing-per-pull-request/adr.md),
2026-12-23. The rest holds.

# Decision records are read when a change is designed, not when it is built

**Decided:** whoever writes a change reads the decisions that bear on it. The agent that builds the
change isn't given them.

**For your change**
- Read the [list](../README.md), and open the records whose line fits.
- Write what follows from them into the spec, the design and the Task, in full. A record's number alone
  tells the building agent nothing.
- A choice that goes against a record, or that a later change would have to make again, gets a new
  record together with the proposal. It is never an item in the task list.
- A step that builds doesn't open `docs/decisions/`. `FACTORY.md` states a rule, not where it was decided.

**Turned down**
- Every agent reads the records: whatever an agent is told becomes a requirement to it, and the reasons
  are no use once the change is designed.
- One long document per decision, [MADR](https://adr.github.io/madr/)'s full template included: the reader
  goes through the research to find the decision.
- A knowledge graph ([#190](https://github.com/tunnel49/loom/issues/190)): a larger idea, not needed for this.

**Look again when** the list is too long to read whole, a change is designed against a record nobody
found, or #190 is picked up.

**Evidence:** [tried on eight earlier uses of a record](evidence.md), 2026-12-23.
