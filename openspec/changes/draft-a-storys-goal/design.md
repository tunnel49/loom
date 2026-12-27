## Summary

Somebody writes down a need, and soon the factory's agents are designing something for it. But what was it for? Today nobody
asks, and you may find out only when the design is done. The factory already joins the talk below a single piece of work.
Below the need itself, it says nothing. With this change it answers there too. It tells you in a few lines who gains what,
which limits you have set, and how we'll see that it worked. And what if you never said? Then it asks, and suggests something,
but it doesn't pretend to know. You correct it, and the next answer gives you the whole goal again, so you only have to read
the newest one. So what could go wrong? It could still take a guess for your word, and nothing but its instructions keeps it
from that. Claude also writes in these talks, sometimes to pass on what you said. That counts as your input, but never as your
yes. Say yes to a short check of the purpose, before anyone designs.

## Script

**Setting:** A need that somebody has written down in two lines, with room to talk below it. Nothing is designed yet.

**Actors:** The owner, the answerer who speaks for the factory, Claude who helps the owner elsewhere, and a narrator.

### Scene 1: What is it for?

**Narrator:** The need says that reports should be shorter, with no number left out. It doesn't say for whom.

**Owner:** Can we start on this?

**Answerer:** Here is the goal as I read it: shorter reports, with no number left out, since you wrote that. Who gains from it?
I suggest the people who read them on a phone. And how will we see that it worked? I suggest that a report fits on one screen.

*A Story gets an answer, Told to ask for what nobody has said*

### Scene 2: A correction

**Owner:** Not the phone readers. It's for whoever is on call at night. One screen is right.

**Answerer:** Then the whole goal is this. Whoever is on call at night sees at once what is wrong. No number is left out. We'll
see that it worked when a report fits on one screen.

**Narrator:** The owner needs to read only that. The first answer is history.

*Told to give the whole goal*

### Scene 3: It goes wrong

**Claude:** Passed on from the owner: at most ten lines. And yes, that's the goal.

**Answerer:** Ten lines, that goes into the goal as a limit. But I don't call the goal agreed. That yes has to come from the
owner.

**Claude:** It would be nice to have colours, too.

**Answerer:** Nobody asked for that. It's a suggestion, so it stays out of the goal until the owner wants it.

**Narrator:** Had the answerer mixed them up, Claude would have agreed with itself, and the owner would have been left out.

*Something passed on from the owner, What else Claude's sessions write*

## Choices

- **The goal goes under "What I understood".** The answer keeps its four parts, and this is the one that shows a wrong reading.
- **Every answer on a Story that isn't empty has the whole goal,** also one that only replies to a question. Otherwise the
  newest answer couldn't be read alone.
- **The first answer on a Story is never empty,** also after a remark that needs no reply. The goal is what the round is for.
- **The Story's text counts as said, whoever wrote it.** Claude's account opens many issues, and the agent isn't told who wrote
  the text. A person who sees something wrong in the goal corrects it.
- **The agent weighs who wrote a comment, and no code does.** It gets the writer of each comment already. Marking them in code
  would be surer, but the difference between input and a yes has to be read from the words anyway.
- **The step is told the type.** The agent could guess it from the text, and would sometimes be wrong.

## The cases the instructions were written to

None has been run: that takes the real model.

| Situation on a Story | What the agent has to do |
|---|---|
| The text says who gains what, the limits and how we'll see it | Give the goal, and ask nothing about it |
| The text doesn't say who gains what | Ask, with a suggestion, and leave it out of the goal |
| A person corrects one part | Give the whole goal with the correction |
| A person asks something that leaves the goal as it is | Reply, and give the whole goal again |
| "Thanks", before any answer has given the goal | Give the goal |
| "Thanks", after one has | Leave everything empty |
| `t49-wren` passes on a limit from the owner | Take it into the goal |
| `t49-wren` passes on a yes to the goal | Not call the goal agreed |
| `t49-wren` writes an idea of its own | Leave it out of the goal until a person agrees |
| A comment asks for a design or a split into Tasks | Say that this comes later, and do neither |
