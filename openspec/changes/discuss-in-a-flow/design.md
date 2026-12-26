## Summary

The factory has learned to read a conversation and to think of an answer. But the answer stays in its own workshop, where
you never look. With this change, it comes to you: you write a comment on a piece of work, and a little later the reply
stands below it. How do you know that somebody is on it? Your comment gets a pair of eyes as soon as the work on it begins.
And when there is nothing to say, the eyes are all you get. Does the factory sit there and wait for you? No. It reads,
answers and goes away, and your next comment wakes it again. So what could go wrong? It could fail halfway, and you would
wait for nothing. That is why it then tells you so, in a comment of its own. It could also take a while, because the
factory's agents still take turns at one desk. If you say yes, you say yes to that way of talking: one short visit for each
time you write, and nothing in between.

## Script

Setting: a piece of work for the factory, with a conversation below it. Elsewhere, the factory is building something else.

Actors: Narrator; Person, who owns the piece of work; Flow, which leads the conversation; Answerer, the agent that thinks.

### Scene 1: Three thoughts, one answer

**Person:** Does it count empty lines? Oh, and make it quick. And what about long files?

**Narrator:** Those were three comments. The last one gets a pair of eyes.

**Flow:** I read all of it, and I ask the answerer once.

**Answerer:** Empty lines count. Long files are fine. One question back: what if the file is missing? I'd stop and name it.

**Flow:** That goes below your comments, with a note of how far we had read. My other two starts find nothing left to do.

*Several comments in a row, All four parts, The round starts*

### Scene 2: Thanks

**Person:** Great, thanks!

**Flow:** Here are the eyes. The answerer says that nothing needs an answer, so I say nothing.

*Nothing to say*

### Scene 3: The desk is taken

**Person:** The factory is busy building. Do I have to wait until that is done?

**Flow:** Not for the whole building. I don't touch the code, so I need no key to it. But the agents share one desk, and I
wait until the one who sits there gets up.

*A build is open*

### Scene 4: It goes wrong

**Narrator:** This time, the answerer falls over halfway.

**Flow:** I couldn't answer this time. Here is the page that says why. Write again, and I try again.

**Person:** At least I know. Yes, please try again.

**Narrator:** The question still counts as open, so the next visit takes it up.

*The step fails, A start after a round that failed*

### Scene 5: Someone asks where it doesn't belong

**Narrator:** A person writes below something that the factory isn't working on.

**Flow:** That isn't mine. I start nothing, and I write nothing there.

*An issue that isn't active, Another type of issue*

## A round

```mermaid
sequenceDiagram
  actor P as Person
  participant I as Issue
  participant F as Flow discuss
  participant S as Step discuss
  P->>I: comments
  Note over I,F: a start from the form, and later from the comment itself
  F->>I: is it an active Task, and what came after the last answer?
  F->>I: 👀 on the newest comment
  F->>S: runs it once
  S-->>F: an answer and how far it had read
  alt something to say
    F->>I: the answer, which names that comment
  else nothing to say
    Note over F: ends
  else the round failed
    F->>I: that it failed, with a link to the run
  end
```

## Choices

- **A flow for each round, not one that waits.** The Task suggests it and leaves it to this approval. Record 0030 already
  says that a comment starts a flow. Nothing is open while a person thinks, so nothing has to follow a new version of the
  code, a closed issue or a label that comes off. To be looked at again when a discussion has to act while nobody writes,
  such as to remind someone.
- **The answers alone say where the discussion stands.** The 👀 could count as well, as a sign that a comment was dealt with.
  But a round that broke off has set it too, and the two could contradict each other. The price is small: after a "thanks"
  that got no answer, a start without a new comment runs the agent once more.
- **The same people count as for the agent.** A comment by someone without Write never reaches the agent, so it starts no
  round and gets no 👀.
- **Text and not a code fence.** The factory's other comments show an agent's words in a fence. Its lines don't wrap, and
  these answers are read on a phone. So the text is made harmless sign by sign, which is more to get right.
- **No reason in the comment about a failure.** It can quote what an agent wrote. The run's page has it.
- **No waiting for Claude's limit.** A build waits up to five hours. A person who asked something hears at once that it
  didn't work.

## Risks

- A round waits in the sandbox behind another step. → Accepted at first. The 👀 shows that it has begun.
- A job that is lost leaves its round open, and nobody is told. → The next comment's job goes on with it.
- The code is there before the workflow lines that a person adds. → The form starts a round until then, and nothing else
  changes.
