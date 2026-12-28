## Summary

The factory only takes orders from people who may change loom. If anybody else edits a Task, the factory refuses it. That stays as it is. But the
factory also refuses the Tasks it files itself. Why? Because every Step first asks who wrote the issue last, and the factory files its Tasks under
the name that GitHub gives to automated jobs. That name has no rights in loom. So somebody has to edit each Task by hand before the work can start,
and that edit says nothing about whether the Task is any good. With this change, a Step also accepts a Task that the factory filed itself, as long as
nobody has changed it since. What if somebody has? Then it is no longer what the factory wrote, and the Step asks who changed it last, as it does
today. A stranger is refused, also when one of our own jobs changed something after the stranger did. What is lost? Nobody is made to open a Task any
more before its design is written, so a wrong assumption in it can get as far as the design. There a person still has to approve it.

## Script

Setting: loom, after the factory has split a Story into Tasks.

Actors: Narrator; Prepare, the job that reads the issue before the agent starts; Owner; a visitor without rights in loom.

### Scene 1: The Task as it was filed

**Owner:** I read the Task that the factory filed. It's right, so I set the label and change nothing.

**Prepare:** A job in loom filed this issue, and nobody has changed its title or text since. That is what the factory wrote. I hand the Task on, and
the design gets written.

*An issue that the factory filed*

### Scene 2: Somebody else was there

**Narrator:** A visitor has got to change the text of another Task after the factory filed it.

**Prepare:** This one has been changed, so I ask who did it last. It was the visitor, who lacks Write in loom. I stop here and name them in the log. No
agent starts.

*Someone else changes what the factory filed*

### Scene 3: A job came after the visitor

**Narrator:** A visitor has written an issue. Later a job in loom changed its title.

**Prepare:** The last change is from a job of ours, but the factory didn't file this issue, and the text can still be the visitor's. I stop.

*A stranger's text that a job changed afterwards*

## Choices

- **Filed by the factory and never changed, and not only changed last by the factory.** A job that changes a title leaves the text as it was, and
  that text can be a stranger's. An issue that has never been changed holds what the factory wrote and nothing else. The price is that a Task which a
  job changes after filing it needs a person's edit, as today. No job does that.
- **Any issue in loom that a job filed counts, and not only a Task.** The Steps don't ask what type an issue has. The Flows still decide which Tasks
  start.
- **The refusals keep their messages,** also the one for a workflow in another repository, which says that a role can't be read. Better words would
  be another change.

## What gets past

- **A workflow added to loom later that copies a stranger's text into an issue** would have that text trusted. None was found today: the Flow
  `split` files Tasks, and the other issue that a job opens is a warning of what Temporal costs, in loom's own words. Only someone with Write in
  loom can add a workflow there.
- **An issue that a workflow filed in another repository and somebody then moved to loom** may keep its author, and would then be accepted. This wasn't
  tried. Only someone with Write in loom can move one there.
- **A sub-issue with a stranger's text whose title a job changed afterwards** is still given to an agent that gets the sub-issues of a Story, since the
  rule for those asks only who wrote last. That is so today, no job does it, and this change leaves it as it is.
