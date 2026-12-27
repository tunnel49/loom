## Summary

When the factory has designed something, it asks you to approve it. And what do you read first? A title that stops in the middle, and a
sentence that repeats the name of the work and tells you nothing. So somebody rewrites it by hand, every time. With this change, the
one who wrote the design also says what will be different, and why that is needed. The same goes for a decision that is written down.
Why wasn't it so from the start? Because this text ends up in the history of the code, and there a few careless words can close
somebody's work. So the factory breaks whatever in them could act. What could go wrong? The title may not fit. Then the attempt fails,
says why, and has to be started again. And the text may promise more than the design holds, so you still read the design. If you say
yes, you can see what you are approving before you open anything else.

## Script

Setting: a pull request with a design has just been opened, and a person has a minute to spare.

Actors: Narrator; Designer, the agent that wrote the design; Factory, which opens the pull request; Owner, who approves it.

### Scene 1: The first thing you read

**Designer:** Words in a file are counted. That is the title. Writers had to open an editor to see how long a text is. That is why.

**Factory:** I open the pull request with your words. Below them I add where the work comes from, and what a yes means.

**Owner:** So I know what this is, and I haven't opened the Task. Now I read the design itself.

*A Task gets a proposal, A design's What and Why*

### Scene 2: Words that would do something

**Designer:** This is needed because the old way broke. It also closes number one.

**Narrator:** In the history of the code, that last sentence is an order. Number one would be closed, and nobody asked for that.

**Factory:** I keep the sentence, but I pull the sign and the number apart. You can read it, and it does nothing.

*A What and a Why that try to act*

### Scene 3: A title that doesn't fit

**Designer:** My title is a long one. It says everything.

**Factory:** It is too long, and I don't cut titles any more. I open nothing, and I say why.

**Owner:** That costs me another run. Does it happen often?

**Narrator:** It shouldn't. The designer is held to the length while it still works, and can shorten the title itself.

*A title that is too long*

## Choices

- **The agent writes the three texts, instead of the factory taking them from the files.** The Why of a proposal is written for the one
  who builds the change, and is often long. A proposal has no line that would do as a title, and a decision record has no Why at all.
- **The title is `docs: ` and what will be true. The words "propose" and "record" go.** They took seven or eight of the 60 characters, and
  "propose a Task says what it assumes" isn't a sentence. Until the type `spec` comes
  ([loom#628](https://github.com/tunnel49/loom/issues/628)), only `docs` in the title tells a design from what is built. The Why says it
  in words.
- **A title that can't be used fails the step.** Going back to the old template would open the kind of pull request that this change is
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
