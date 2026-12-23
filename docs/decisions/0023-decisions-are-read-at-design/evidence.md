# Evidence for 0023: would the list and short records have been enough?

2026-12-23. Loom's OpenSpec changes name a decision record eight times. For each, the question was
whether the list alone gives the designer what the change used, or whether the record has to be opened.

| Change | Record | What the change used it for | The list's line is enough |
|---|---|---|---|
| step-works-on-issue | 0007 | An account with the role Write isn't an operator | Yes |
| act-starts-model-proxy | 0015 | DirectFS on is ruled out | Yes |
| planning-apply-tolerates-intake | 0013 | intake adds issues without approval | Yes |
| add-agent-sandbox | 0003 | The credential is the subscription's token | Yes |
| add-agent-sandbox | 0015 | What DirectFS off costs | No, the record |
| issue-from-write-access | 0007 | Changed the decision | No, the record |
| intake-sets-backlog | 0013 | Changed the decision | No, the record |
| planning-leaves-project-settings | 0008 | Changed the decision | No, the record |

**How much is read.** The list is about 450 words, and the 20 records together about 8,400. The four
records above are 142 to 1,099 words long. Tackler's record on its GitHub provider
([tackler#336](https://github.com/tunnel49/tackler/pull/336)) came to 992 words, with the decision after
two thirds of them; a draft in the new shape held it in 177.

**What it changed in the shape.** Three of the eight changed a decision. Two of those had "Update ADR" as
an item in their task list, so whoever built the change also wrote the record. The third left it out, and
the record followed in another pull request. So a new record comes with the proposal, and is never a
task.

**OpenSpec's part.** With version 2.3.0, a rule under `rules.proposal` in `openspec/config.yaml` is in
the instructions for writing the proposal, and not in those for the design, the tasks or the
implementation. The file's `context` is in all of them.

**Not tested**
- No agent has designed a change with the list. The table was made by the session that wrote the list,
  which knew what each change had used. The first real changes will show whether an agent finds the
  right line.
- The eight are changes that did name a record. Changes that should have and didn't aren't in it.

## How others mark a choice nobody evaluated
Read 2026-12-23, when "Provisional" was added. [Microsoft](https://learn.microsoft.com/en-us/azure/well-architected/architect-role/architecture-decision-record)
and [Martin Fowler](https://www.martinfowler.com/bliki/ArchitectureDecisionRecord.html) both advise writing
down how confident a decision is, since low confidence helps when it is looked at again. Olaf Zimmermann's
[definition of done](https://ozimmer.ch/practices/2020/05/22/ADDefinitionOfDone.html) asks for evidence, and for
when the decision will be revisited. We use one word instead of a scale: it says what was done, which is a
fact, and it shows in the list without opening the record.
