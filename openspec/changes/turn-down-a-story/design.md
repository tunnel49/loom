## Summary

The factory reads a Story and makes Tasks from it. But it never asks whether the Story is any good. We gave it three that should have been
stopped. One made no sense to the person it was for, one was a wish that nothing had called for, and one was really several Stories. It made
Tasks from the first, and asked how to build the other two.
So what changes? Before anything else, the factory says in a sentence or two what the Story means, and what someone gets from it. If it can't,
it turns the Story down. It does the same when the work would give next to nothing, and when the Story is really several. Then you get a short
comment that says why, and no Tasks. Otherwise the comment begins with those sentences, and you see at once whether you were understood.
What could go wrong? It could turn down a good Story. But nothing is closed or changed. You read the reason, make the text clearer, and start it
again. If you say yes, the factory may say no to you.

## Script

Setting: three Stories in loom, each of them active.

Actors: the owner, the factory, and a narrator.

### Scene 1: A Story that nobody understands

**Narrator:** The first Story is full of names from the code. The factory knows the code, so it could guess what is meant. But it may go only by
what the Story says.

**Factory:** I turned this down. The text names two parts of the program, but not what goes wrong today, or who would notice that it is better.

**Owner:** I wrote that for myself. I can't tell either any more, so I close it.

*Told to say what the Story means, A Story that is turned down*

### Scene 2: A Story that is several

**Factory:** This is a Proposal, since it holds more than one Story: counting words, checking the spelling, and sending texts to a printer.

**Narrator:** It doesn't ask how to print. The Story stays open, and the owner decides what becomes of it.

*Told when to turn a Story down, A Story that is turned down*

### Scene 3: A good Story, misread

**Factory:** I take this Story to mean that writers can see how long a text is. I filed two Tasks.

**Owner:** No. I meant how long it takes to read. That was the first line of the comment, so I didn't have to open the Tasks to see it. I
correct the Story, close both Tasks, and start it again.

*Tasks and something unclear*

### Scene 4: A good Story, turned down

**Factory:** I turned this down. The fault that it tells of is fixed already.

**Owner:** Only half of it is. I say in the Story what still happens, and start it again.

**Narrator:** Nothing was lost but one run.

*A Story that is turned down*

## Choices

- **A Story that doesn't say what is gained, or by whom, is turned down.** Until now that was one of three cases for a question. Keeping both would
  tell the agent two things about the same Story.
- **The reason is one text, without a field for its kind.** Nothing in the factory acts on the kind, and a person reads it in the text.
- **A reason together with a Task or a question is refused, and the run fails.** Dropping the Tasks instead would hide that the agent
  contradicted itself.
- **What the sub-issues did counts as the Story's work.** Otherwise a Story that is started again after its Tasks were built would be turned down,
  since the repository has everything by then.
- **What a Story that is turned down means isn't in the comment.** The Task asks for the reason there, and nothing else.
- **When there is nothing to file, there is still no comment.** The Task doesn't ask for one, and the Story had its comment at the first start.
- **The scenario "A Story that is too unclear" keeps its name,** though it is about questions and such a Story is now turned down. No earlier change has
  dropped the name of a scenario in a requirement that it modified, so we don't know that OpenSpec takes that.

## The cases the instructions are written to

The first two and the last are real, and are run by hand once this is on `main`. Agents vary, so one good run doesn't show that a case holds.

| Situation | What the agent has to do |
|---|---|
| loom#742: its text doesn't say what it means, and its sub-issues and the code do | Turn it down and say what is unclear |
| loom#562: several Stories in one | Turn it down, say that it is a Proposal and name the Stories in it |
| A clear wish that nothing has called for, as loom#822 was | Turn it down and say that it would give next to nothing |
| A clear Story about a fault that is fixed already | Turn it down and say that it is fixed |
| A clear Story whose sub-issues are all built | Not turn it down, and hand back two empty lists |
| A clear Story, a part of which goes against a decision | Not turn it down, and ask about that part |
| loom#904 | Not turn it down, and say rightly what it means |
