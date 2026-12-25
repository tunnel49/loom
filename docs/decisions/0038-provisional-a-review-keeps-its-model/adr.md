# Provisional: a review keeps its model, and the other steps may switch

**Decided:** when the API refuses a request for safety, a review fails and says which model refused. The steps that
write something, such as code or a change, go on with an older model, as Claude Code does by itself.

**For your change**
- A step whose result is findings runs with Claude Code's setting `switchModelsOnFlag` as `false`. Leave it alone in the
  other steps.
- Whatever runs reviewers has to cope with one that has no result, and name it.

**Turned down**
- No switch in any step: a stopped build costs more, and what it writes is reviewed whichever model wrote it.
- Letting reviews switch: the findings would carry the name of a model that didn't write them, and reviewers on two
  models are there to be compared.

**The strongest case against:** an older model can still find a real fault, and a failed review finds none. The review
could go on and say which model answered, but that takes more code.

**Look again when** a real review is refused, or when it matters for a step which model wrote its result.

**Evidence:** 2026-12-24. The switch and the setting were measured against a fake API that refuses
([PR 657](https://github.com/tunnel49/loom/pull/657)), and 40 sandbox runs had no such switch. The options weren't
compared on real reviews. It couldn't wait, since the reviewers on two models are being compared now.
