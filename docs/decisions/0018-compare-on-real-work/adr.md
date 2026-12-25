# Ways of working are compared on real work, and no person picks

**Decided:** prompts, models and ways to split work are compared on our own Tasks, by measures. Nobody picks
between diffs by hand.

**For your change**
- A variant is one combination of prompt, model and tool version. Score it without knowing which is older.
- Measure hidden acceptance tests, lines changed, tokens and minutes. A shorter prompt gets a small
  advantage, but not for leaving out a rule ([0037](../0037-removing-an-instruction-takes-a-case/adr.md)).
- Nothing writes hidden tests yet, so whether the code is right can't be scored so far.
- Archive every run, and don't run again what was already run.
- One result says little: Tasks differ, so it takes many.

**Turned down**
- A person ranking diffs: keeps someone in the loop that the factory should do without.
- A small fixed set of tasks: favours whatever is tuned to those few.

**Look again when** review agents can score the code, or a big change such as a new model needs a quick
answer.

**Evidence:** 2026-12-22, [the reasoning](evidence.md), the plan on
[#305](https://github.com/tunnel49/loom/issues/305) and [the sources](../../sources.md#the-direction).
