## Summary

The factory reads a Story and makes Tasks from it. But it never asks whether the Story is any good. We gave it three that should have been
stopped. One made no sense to the person it was for, one was a wish that nothing had called for, and one was really several Stories. It made
Tasks from the first, and asked how to build the other two.
So what changes? Before anything else, the factory goes through what the Story says has really happened. Who was hit, and would it have gone
better with the Story done? It can't get through that by saying the Story over again in other words. If the text tells of nothing that happened,
or if hardly anything would have gone better, it turns the Story down. It does the same when the Story is really several. Then you get a short
comment that says why, and no Tasks. Otherwise the comment begins with those cases.
What could go wrong? It could turn down a good Story, because its text leaves out what happened. But nothing is closed or changed. You read
the reason, add what is missing, and start it again. If you say yes, the factory may say no to you.

## Script

Setting: three Stories in loom, each of them active.

Actors: the owner, the factory, and a narrator.

### Scene 1: A Story that wouldn't have helped

**Narrator:** The first Story sounds right. It has the right form, and it tells of failures that really happened. So the factory takes them one
by one.

**Factory:** I turned this down. The largest failure is about another program, and would have happened all the same. For the only one that
would have been found earlier, the text doesn't say what it did, or to whom.

**Owner:** I couldn't tell what I would get from it either. I close it.

*Told to go through the Story's cases, A Story that is turned down*

### Scene 2: A Story that is several

**Factory:** This is a Proposal, since it holds more than one Story: counting words, checking the spelling, and sending texts to a printer.

**Narrator:** It doesn't ask how to print. The Story stays open, and the owner decides what becomes of it.

*Told when to turn a Story down, A Story that is turned down*

### Scene 3: A good Story, misread

**Factory:** A writer sent a text that was four pages too long, and it came back. With this Story done, they would have seen the number of pages.
I filed two Tasks.

**Owner:** No. It was too long to read aloud in the time they had. That was the first line of the comment, so I didn't have to open the Tasks to
see it. I correct the Story, close both Tasks, and start it again.

*Tasks and something unclear*

### Scene 4: A good Story, turned down

**Factory:** I turned this down. The fault that it tells of is fixed already.

**Owner:** Only half of it is. I say in the Story what still happens, and start it again.

**Narrator:** Nothing was lost but one run.

*A Story that is turned down*

## Choices

- **The factory goes through cases, and isn't asked what the Story means.** That was tried first, see below.
- **A Story that doesn't say what is gained, or by whom, is turned down.** Until now that was one of three cases for a question. Keeping both would
  tell the agent two things about the same Story.
- **The reason is one text, without a field for its kind.** Nothing in the factory acts on the kind, and a person reads it in the text.
- **A reason together with a Task or a question is refused, and the run fails.** Dropping the Tasks instead would hide that the agent
  contradicted itself.
- **What the Story's own sub-issues have put right is no reason to turn it down.** Otherwise a Story that is started again after its Tasks were
  built would be turned down.
- **A Story that only wishes for something is turned down,** also when the wish is clear. It has to tell of something that happened.
- **The cases of a Story that is turned down aren't in the comment.** The reason says what matters of them.
- **When there is nothing to file, there is still no comment.** The Task doesn't ask for one, and the Story had its comment at the first start.
- **The scenario "A Story that is too unclear" keeps its name,** though it is about questions and such a Story is now turned down. No earlier change has
  dropped the name of a scenario in a requirement that it modified, so we don't know that OpenSpec takes that.

## What was tried

On 2026-12-27 three wordings were given to the model with nothing but a Story's title and text, each time in a new session. The right answer is to
turn down the first three and not the last.

| Asked for first | loom#742 | loom#562 | loom#822, a wish | loom#904 |
|---|---|---|---|---|
| What the Story means | turned down in 1 of 2 | not tried | 0 of 1 | 0 of 1 |
| One concrete example, before and after | 0 of 3 | 2 of 2 | 0 of 2, with a made-up example | 0 of 2 |
| What happened in each case, and what would have happened instead | 5 of 5, later 0 of 8 | 2 of 2 | 2 of 2 | 0 of 4 |

The last wording is the one in the proposal. Tried again in the evening, it accepted loom#742 in all of 8 tries, and we don't know why. So a Story
that only wishes is turned down, but one like loom#742, with real failures that its work would hardly have prevented, may still be accepted.
[All tries](https://github.com/tunnel49/loom/issues/902#issuecomment-8128609329).

 One of its lines, on what has been put right already, was reworded for the last run on loom#742 and
on loom#904. The step's agent also has the repository, which these sessions didn't have. That is tried once this is on `main`.
