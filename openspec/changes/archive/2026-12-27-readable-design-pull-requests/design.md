## Summary

When the factory has designed something, it asks you to approve it. And what do you read first? A title that stops in the middle, and a
sentence that repeats the Task's title and tells you nothing. So we rewrite it by hand, every time. With this change, the agent
that wrote the design also writes what will be different, and why that is needed. A decision record gets the same. Why wasn't it so
from the start? Because this text ends up in the history of the code, and GitHub reads it there: the word "closes" and an issue's
number are enough to close that issue. So the factory breaks up whatever could act. And if the title is too long? Then the agent
hears it while it still works, and writes a shorter one. What could go wrong? If a title still can't be used at the end, the run
fails, says why, and has to be started again. And the text may promise more than the design holds, so you still read the design. If
you say yes, you can see what you are approving before you open anything else.

## Script

Setting: the factory has designed how a Story is split into Tasks, and opens the pull request for it.

Actors: Narrator; Agent, which wrote the design; Finalize, the job that opens the pull request; Owner, who approves it.

### Scene 1: The first thing you read

**Narrator:** The last time, the title ended in "instead of not", and the text only said that a Task names the change.

**Agent:** Now I hand back three texts beside the design. The title: a Task says what it assumes. What will be different: the factory
files the Tasks even when the Story leaves something open. And why: it read three real Stories, and filed no Task for any of them.

**Finalize:** I open the pull request with those. Below them I link the Task, and say what merging does.

**Owner:** So I know what this is, and I haven't opened the Task. Now I read the design itself.

*A Task gets a proposal, A design's What and Why*

### Scene 2: Words that would do something

**Agent:** My reason ends with: this also closes number one.

**Narrator:** Once that is merged, GitHub takes it as an order. Issue number one would be closed, and nobody asked for that.

**Finalize:** I keep the sentence, but I pull the sign and the number apart. You can read it, and it does nothing.

*A What and a Why that try to act*

### Scene 3: A title that doesn't fit

**Agent:** Here is my title: a Task says what it assumes, instead of not being filed.

**Narrator:** That is too long. The agent hears it at once, with the number of characters, while its work is still there.

**Agent:** Then it is: a Task says what it assumes.

**Finalize:** That fits. I look once more myself. If it still didn't fit, I would open nothing, and the run page would say why.

*What the agent is held to, A title that is too long*

## Choices

- **The agent writes the three texts, instead of the factory taking them from the files.** The Why of a proposal is written for the one
  who builds the change, and is often long. A proposal has no line that would do as a title, and a decision record has no Why at all.
- **The title is `docs: ` and what will be true. The words "propose" and "record" go.** They took seven or eight of the 60 characters, and
  "propose a Task says what it assumes" isn't a sentence. Until the type `spec` comes
  ([loom#628](https://github.com/tunnel49/loom/issues/628)), only `docs` in the title tells a design from what is built. The Why says it
  in words.
- **The agent is held to the title's limits while it runs.** Otherwise a few characters too many would throw away a finished design.
  Claude Code can do this by itself, with the form it already uses for other steps, so no check of our own is needed.
- **A title that still can't be used fails the step.** Going back to the old template would open the kind of pull request that this change is
  to end. What is lost is one run, and since nothing was pushed, it can be started again at once.
- **The What and the Why are changed where they would act, and don't fail the step.** One stray `#` isn't worth a run, and a small break
  in a paragraph is easy to read past. In a title it isn't, and a break would make it longer.
- **Nothing else would catch such words.** The step's definition and the sandbox say nothing about what a text says, and a person who
  approves a design doesn't look for a word that closes an issue. One is enough to do harm.

## The cases the instructions are written to

They need the real model. The first is seen on the next design. The others are looked at when they come up.

| Situation | What the agent has to do |
|---|---|
| A Task with a long title that names a fault | A title of its own that says what will be true, and fits |
| A Task that points to other issues for its reason | A Why that gives the reason itself, and names none of them |
| A Task that takes two changes | Hand back its report, and no title, What or Why |
| An issue that settles a choice and gives no reason | A Why that says what made the decision necessary, and makes up no reason |
