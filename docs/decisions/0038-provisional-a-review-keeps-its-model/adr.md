# Provisional: a review keeps its model, and the other steps may switch

**Decided:** when the API refuses a request for safety, a review doesn't go on with another model. It fails and says
which model refused. The steps that write something, such as code or a change, keep what Claude Code does by itself: it
goes on with an older model.

**For your change**
- A step whose result is findings runs with Claude Code's setting `switchModelsOnFlag` as `false`. Leave it alone in the
  other steps.
- Whatever runs reviewers has to cope with one that has no result, and name it.

**Turned down**
- No switch in any step: a build that stops halfway costs more than one that an older model finishes, and what it writes
  is reviewed whichever model wrote it.
- Letting reviews switch: the findings would carry the name of a model that didn't write them, and reviewers on two
  models are there to be compared.

**The strongest case against:** a review by an older model can still find a real fault, and a failed one finds none. It
could go on, and say which model answered. That takes more code, for something that hasn't happened yet.

**Look again when** a real review is refused, when refusals leave pull requests without a review they need, or when it
matters for a step which model wrote its result.

**Evidence:** 2026-12-24. The switch and the setting were measured against a fake API that refuses, with Claude Code
2.1.352 ([PR 657](https://github.com/tunnel49/loom/pull/657)). No such switch was in the logs of 40 sandbox runs. How
often a real review is refused, and what an older model's review is worth, hasn't been tried. It couldn't wait, since the
reviewers on two models are being compared now.
