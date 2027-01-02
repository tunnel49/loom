# What the designs showed

Counted on 2026-12-31: the 22 designs in loom since 2026-12-27 whose Task the Step `split` had filed. One reader sorted them, so
the numbers are rough.

| Where the fault or dead end came from | Designs | Pull requests |
|---|---|---|
| No fault that we know of | 8 | #1037, #1041, #1054, #1055, #1115, #1153, #1161, #1198 |
| The Task or its Story had settled the point, and that didn't stand | 2 | #1001, #1154 |
| The direction changed after the Task was filed | 4 | #1132, #1137, #1172, #1184 |
| The Task had named the point, and the design got it wrong or left it untried | 5 | #1024, #1035, #1040, #1142, #1192 |
| It arose in the design alone | 3 | #1075, #1036, #1129 |

**`split` designs already.** The Task #1145 fixes the command, the four parts of its file and what happens when GitHub refuses.

**`propose` knows less.** It gets the Task and its comments, and not the Story.
- #1192 kept a default for good that a later Task of the same Story, #1190, takes away.
- #1129 and #1137, for two Tasks of one Story, each rewrote the requirement "A week takes few requests" in another way. Whichever was
  merged last would have undone the other. #1137 was closed for another reason first.

**What made a waiting Task out of date.** It happened to five: #999, #1043, #1047, #1113 and #1183. Each time it was a decision, or a
Task of another Story. No case was found where an earlier Task of the same Story did it. That says little about designs written
long ahead, since so far each was written only shortly before its build.

**When a decision is missing.** In #985 the agent only assumed who writes the text of a pull request, and its design has waited for
that since 2026-12-28. In #1109 it asked for one decision and filed the Tasks beside it. The answer came within minutes and became
record 0044.

**What others found.** Anthropic advises against
[splitting work by its kind](https://claude.com/resources/articles/building-multi-agent-systems-when-and-how-to-use-them), such as one
agent that plans and one that builds, because each handover loses context. It finds a separate agent useful for checking.

**Not tested:** a run that writes several designs. A design cost $0.87 on average over 13 runs, and an agent has 120 turns.
