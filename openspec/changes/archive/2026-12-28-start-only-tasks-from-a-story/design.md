## Summary

A test was built that nobody needed. How? One of the Claude sessions noticed a small gap, wrote a Task for it, and started the build itself. The
factory never asked who it would help. It asks that only of a Story, and this work had none. So what changes? In loom, the factory starts work
only on Tasks that it made from a Story itself. Whoever wants something done writes a Story, and the question comes first. There is also a list
of people whose Tasks start without that. It is empty for now. And the Tasks we have already? They go on as before. What could go wrong? A
small fix now takes a detour, by a Story and a run that splits it, and that run waits in line like all the others. That is what you say yes to:
a slower start for small things, and no more work that nobody asked about.

## Script

Setting: loom, in January.

Actors: a session, the factory, the owner, and a narrator.

### Scene 1: Past the question

**Session:** I found a check that no test makes. I filed a Task and started it.

**Factory:** I started nothing. You filed this Task, and I only start those that came out of a Story. Say in one who it helps.

**Session:** I can't name anybody. I leave it.

*A Task that a session filed*

### Scene 2: The way in

**Session:** The owner couldn't read a pull request yesterday. I wrote that down as a Story.

**Factory:** That happened to somebody, and this would have helped. I made one Task from it, and I start it.

*A Task that the factory made from a Story*

### Scene 3: A name on the list that doesn't belong

**Narrator:** Somebody adds a line to the list, and gets its form wrong.

**Factory:** I can't read who may file Tasks. So I start nothing, and say which file it is.

*The setting can't be read*

## Choices

- **The way in is a Story, and not the same question asked again of each Task.** A second check would be one more agent on the same input. Now
  there is one place where the question is asked.
- **The flows check it, not the workflow that a label starts.** A Task can also be started from the form, which is how loom#799 was.
- **It goes by who filed the Task.** GitHub sets that and nobody can change it. A label or a line in the text could be set by whoever wants to
  get past.
- **A list of logins, and not a team on GitHub.** To see who is in a team, the job would need a right it doesn't have. The list is empty, so no name
  is in the repository. Record 0007 says that none should be, so the first one to be added needs a look at that record.
- **Tasks filed before 29 December go on.** About 80 are open. Turning each back into a Story would cost more than looking through them once, and
  that was done on 28 December: 16 were closed.
- **The flow fails instead of ending with "nothing due".** Someone asked for work and won't get it.

## What gets past

- **A session can still write a Story for something nobody needs.** Then the question is asked, and the answer isn't always right
  ([loom#902](https://github.com/tunnel49/loom/issues/902)).
- **A session can edit a Task that the factory filed.** Nothing here notices. A design made from it still needs a person's approval.
- **Another job in loom that files Tasks with its own token** would have the same author. Today only `split` files Tasks. The warning of what
  Temporal costs is an issue of the same author, but it isn't a Task.
