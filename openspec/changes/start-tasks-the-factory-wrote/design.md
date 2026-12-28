## Summary

We want the factory to work on the Tasks it makes itself. It sounds obvious, so why doesn't it? Because every Step first asks who wrote the issue
last, and only trusts people who may change loom's code. The factory files its Tasks under the name that GitHub gives to workflows, and that name
has no such right. So the factory turns down its own work, and somebody has to edit each Task just to put a trusted name on it. That edit proves
nothing. With this change, a Step also accepts that name, but only in loom itself, where every workflow is ours. What if a stranger changes the
text afterwards? Then the stranger was the last to write it, and the Step stops, as it does today. What could go wrong? Nobody is made to open a
Task any more before its design is written, so a wrong assumption in it can get as far as the design. There a person still has to approve it. That
is what you say yes to: one forced stop less, and the approvals stay.

## Script

Setting: loom, after the factory has split a Story into Tasks.

Actors: Narrator; Prepare, the job that reads the issue before the agent starts; Owner; a visitor without rights in loom.

### Scene 1: The Task as it was filed

**Owner:** I read the Task that the factory filed. It's right, so I set the label and change nothing.

**Prepare:** The last to write this issue was a workflow in loom. That is the factory. I hand the Task on, and the design gets written.

*An issue that the factory wrote*

### Scene 2: Somebody else was there

**Narrator:** On another Task, a visitor has got to change the title after the factory filed it.

**Prepare:** The last to write this one was the visitor, who lacks Write in loom. I stop here and name them in the log. No agent starts.

*Someone else changes what the factory wrote*

### Scene 3: The same name elsewhere

**Narrator:** In another repository, a workflow has filed an issue under the same name.

**Prepare:** I don't know whose workflows run there. I stop.

*A workflow's issue in another repository*

## Choices

- **Any issue in loom under that name counts, and not only a Task.** The Steps don't ask what type an issue has, and the rule for sub-issues doesn't
  either. The Flows still decide which Tasks start.
- **The refusals keep their messages,** also the one for a workflow in another repository, which says that a role can't be read. Better words would
  be another change.

## What gets past

- **A workflow added to loom later that copies a stranger's text into an issue** would have that text trusted. None was found today: the Flow
  `split` files Tasks, and the other issue that a job opens is a warning of what Temporal costs, in loom's own words. Only someone with Write in
  loom can add a workflow there.
- **An issue that a workflow filed in another repository and somebody then moved to loom** may keep its author, and would then be accepted. This wasn't
  tried. Only someone with Write in loom can move one there.
