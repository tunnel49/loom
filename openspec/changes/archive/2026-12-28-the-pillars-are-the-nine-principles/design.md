## Summary

We have a command that scores how well the project is doing, under a handful of pillars. We made those pillars up ourselves. What we want to
become good at is something else: the nine principles of hyper-agentic engineering. So how well do we follow those? Today nothing says. With this
change the nine principles are the pillars, and each of our five numbers goes under the principle it says most about. Five of the nine
have no number yet. They are shown all the same, and say so, because an empty place is worth seeing. One more thing changes. Until now a
pillar needed two numbers before it got a score. From now on one is enough. So what could go wrong? A score that rests on one number is easy
to trust too much. That is why a warning stands right beside it. If you say yes, you say yes to where each number goes, to a score from a
single number, and to three new sentences that the tests are written in.

## Script

Setting: Sunday the 27th of December, after a week in which 375 pull requests were merged.

Actors: the owner, the command, and a narrator.

### Scene 1: The week under its new names

**Owner:** How well did we follow the principles last week?

**Command:** The agent isn't done until the checks pass: two point zero, from two metrics. No human reads or writes code: two point zero as well,
but that rests on one metric only.

**Narrator:** The numbers under the scores are the same as before. Only the names above them are new, and who stands with whom.

*Two measured metrics and one*

### Scene 2: A score that says too much

**Owner:** Humans spend their time on problems, not on reviewing. That got a one. Are we that bad?

**Command:** A person approved every pull request. That is all I know about it, and the warning beside the score says so.

**Narrator:** Before, this pillar would have had no score at all, and the owner wouldn't have asked.

*Two measured metrics and one*, *One of a pillar's two metrics is measured*

### Scene 3: Nothing to go by

**Owner:** And handing over goals, not tasks?

**Command:** No score. It has no metric yet.

**Owner:** Then why show it?

**Narrator:** Because it is one of the nine. If it were left out, nobody would see that something is missing.

*A week with too few cases for any score*

## Choices

- **The number of metrics has a column of its own,** and the warning stands there. The score's column then holds a bare number, as today, and the
  sentences that read it keep their meaning.
- **A pillar without any metric says something else than one whose metrics aren't measured.** For the first a metric has to be thought up, and for the second
  a busier week is enough.
- **The metrics are listed in the order of their pillars,** as today. That moves `The factory writes the code` to the end.
- **The old requirement is removed and two are added.** Its name says that two metrics are needed. Renaming it isn't possible as long as the code that runs
  the spec as a test doesn't know renamed requirements.
- **No new decision record.** What the pillars are, and what goes under them, is Behaviour and stands in the spec, where a later change finds it.
