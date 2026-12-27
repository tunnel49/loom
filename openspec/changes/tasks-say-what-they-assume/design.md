## Summary

The factory can read a Story and make Tasks from it. We tried that on real Stories, and got no Task at all. We got questions. They were good
ones, and each came with a suggestion. But somebody had to answer them all before there was anything to look at.
So what changes? The factory now goes by its own suggestion, and files the Task. The Task says near the top what it assumes, and why. If that is
wrong, you correct it right there. Does the factory still ask? Yes, when it can't know what a Story is good for, when the work would
break a decision we have made, and when it belongs somewhere else.
What could go wrong? An assumption could be wrong, and you could miss it. But no filed Task starts by itself. Somebody has to look at it
first, and closing a bad one is quick. If you say yes, you get Tasks to correct, and fewer questions to answer.

## Script

Setting: a Story in loom, "Writers see how long their texts are". It says who gains and what, and leaves the rest open.

Actors: the owner, the factory, and a narrator.

### Scene 1: Something is left open

**Narrator:** The Story doesn't say what happens when a file is missing. Until now, the factory asked, and filed nothing.

**Factory:** I filed the Task. It assumes that a missing file is an error, since the other commands treat it so.

**Owner:** I see that before anything else. It's right, so I leave it.

*Told to say what a Task assumes, A Task's text*

### Scene 2: The assumption is wrong

**Factory:** This Task assumes that only English texts are counted, since all the examples are English.

**Owner:** No, our writers use Swedish too. I correct that in the Task, and what must hold with it. Then I let it start.

**Narrator:** Had the owner missed it, the change that is designed next would have shown it once more, before anything was built.

*A Task's text*

### Scene 3: A decision stands in the way

**Narrator:** Another Story wants changes to the factory itself to go in without a person looking at them.

**Factory:** That goes against a decision you have made. I suggest keeping the decision. I filed the Tasks that don't need it, and left out the
rest.

**Owner:** That one is mine to answer.

*Told what to ask*

## Choices

- **A choice that nobody has made yet is assumed, not asked,** also when later work has to follow it. The Task names three cases for asking,
  and this isn't one. The step `propose` stays as it is: it writes nothing for a Task that rests on such a choice while no decision record
  settles it. So the choice still gets its record before a change is built on it.
- **What a Task assumes has its own part and heading.** As a line under what must hold, it would look like a limit that the Story sets.
- **The part is required, and may be empty.** Then the agent has to think of it for each Task, and one that forgets it is noticed.
- **What the repository has already is left out without a word.** A person who misses it has the Story to compare with. A list of it in the
  comment would be a new part that nobody has asked for.
- **The comment keeps its heading "What is unclear".** What stands under it changes, and its form doesn't.

## The cases the instructions are written to

The first three are real, and are run by hand once this is on `main`. Agents vary, so one good run doesn't show that a case holds.

| Situation | What the agent has to do |
|---|---|
| loom#562: much is open, and some points may be done already | File Tasks that say what they assume, and not ask what it can look up |
| loom#742: it has a suggestion for what is open | File the Tasks that it left out before, built on that |
| loom#822: a part of it goes against a decision | Ask about that part, and leave out what depends on it |
| "Make it better", with no word on who gains what | No Task, and ask what is gained and by whom |
| A part of the work belongs in another repository | Ask about it, and make no Task of it or of what depends on it |
