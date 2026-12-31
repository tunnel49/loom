## Summary

We want the purpose of a piece of work to be right before anything is designed. Today nobody is asked for it. A Story says
that something is needed, its Tasks get their designs, and only a finished design shows that nobody had said what we'd gain.
That happened with the first design for Rust. The factory already answers comments on a Task. With this change it answers on
a Story too, and there it drafts the goal: who gains what, the limits that people have set, and how we'll see that it worked.
And what if nobody has said one of these? Then it asks, with a suggestion, and doesn't fill it in. You correct the draft in a
comment, and the next answer gives the whole goal again, so you only have to read the newest one. What can go wrong? The agent
can still take a guess for something you said. Only its instructions keep it from that, and you see it in the draft. And
Claude's sessions comment too. What they pass on from you counts as your input, but never as your yes.

## Script

**Setting:** The comments on a Story in loom, "The factory can build Rust". It has the label `loom:active`. It says that no
agent has a Rust compiler today, and not who gains from one. Nothing is designed yet.

**Actors:** The owner, the factory, a Claude session with the account `t49-wren`, and a narrator.

### Scene 1: What nobody has said becomes a question

**Owner:** Can we start on this?

**Factory:** This is the goal as I understand it: agents can build and test Rust. Nobody has said who gains from that. I
suggest dialekt, which is written in Rust. Nobody has said how we'll see that it worked, either. I suggest that the factory
builds dialekt's next feature.

**Narrator:** Without this change, the Story gets no answer at all, and the question comes up when the design is done.

*A Story gets an answer, Told to ask for what nobody has said*

### Scene 2: A correction

**Owner:** Yes, dialekt. But one repository can have several languages.

**Factory:** Then the whole goal is this. Dialekt gains: the factory can build it. A repository can have several languages.
We'll see that it worked when the factory has built dialekt's next feature.

**Narrator:** The limit is now in the goal, before anyone has designed one language for each repository. The earlier answer
needn't be read again.

*Told to give the whole goal*

### Scene 3: A session comments

**Claude:** Passed on from the owner: work in Go stays as fast as today. And the goal is agreed.

**Factory:** That work in Go stays as fast goes into the goal, as a limit. That the goal is agreed, I don't take from this
comment. Only the owner can say that.

**Claude:** An image without any language would be useful too.

**Factory:** That one isn't passed on from the owner. It's a suggestion, and stays out of the goal until a person agrees.

*Something passed on from the owner, What else Claude's sessions write*

## Choices

- **The goal goes under "What I understood".** The answer keeps its four parts, and this is the one that shows a wrong reading.
- **Every answer on a Story that isn't empty has the whole goal,** also one that only replies to a question. Otherwise the
  newest answer couldn't be read alone.
- **The first answer on a Story is never empty,** also after a remark that needs no reply. The goal is what the round is for.
- **The Story's text counts as said, whoever wrote it.** Claude's account writes most Stories, so a purpose that a session made
  up can stand there. If all of that were a question, the owner would have to repeat what is right too. In the draft it stands
  in a few lines, where a person sees it and can correct it.
- **A goal isn't the same as a Story.** The three things that make a goal say nothing of Stories. Only two places name the type:
  the flow's list of types it answers on, and the condition in the instructions. So a larger issue can be let in later.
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
