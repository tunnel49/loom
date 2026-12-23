# What a step's result must show is written as rules in CEL

**Decided:** a step's policy says which files may change. What may change inside them, or what the result must show, is a
rule in [CEL](https://cel.dev/) in the step's definition, over facts that loom's own code gathers.

**For your change**
- A new kind of check is a new rule. Write Go only for a new kind of fact, as a collector.
- Give each rule a message that tells the reader what the patch did wrong.

**Turned down**
- Rego, or a fixed list of checks to choose from.
- A fixed test in finalize for each step: every new check would be new code.

**Look again when** a check we need can't be said as a condition over facts.

**Evidence:** 2026-12-16, chosen while designing [the sandbox's checks](../../sandbox.md#checks-what-the-result-must-show).
2026-12-23, the first rule, that only boxes in a task list may be ticked, was tried with `cel.dev/cel-go` 0.33.4: it
accepted ticks, and refused seven other changes.
