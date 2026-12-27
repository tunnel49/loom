## Summary

You write a comment, and the factory looks at it. You know that much, because two eyes turn up. And then? Then you wait, and
nothing tells you who is busy with it, or whether anybody still is. With this change, a short note appears at once that says
the agent is at work, and leads you to it. When the answer comes, the note goes away. So why not write the answer into the
note? Because then your phone would stay silent: an edit reaches nobody. Your own comment also shows how it went. A thumb
means answered, a heart means read, with nothing to add, and a puzzled face means that it failed. So what could go wrong? The
factory itself could drop out halfway. Then the note stays until somebody writes again, and still leads to where the work was.
And a failure comes quietly, since it is written into the note that is already there. Say yes to a note that comes and goes,
and to three small signs that stay.

## Script

**Setting:** A piece of work with a discussion below it, on an ordinary evening.

**Actors:** The person who asks, the flow that keeps watch, the answerer who thinks, and a narrator.

### Scene 1: Who is on it?

**Person:** Should this fail when the file is missing?

**Flow:** I've seen it. The answerer has just sat down, and here is the way to its desk.

**Answerer:** Yes, and it should name the file.

**Flow:** That goes below your question. My note has done its work, so I take it away, and your question gets a thumb.

*The agent is at work, The answer takes the placeholder's place, The comment is answered*

### Scene 2: Thanks

**Person:** Good, then that is settled.

**Answerer:** Nothing to add.

**Flow:** Then I take my note away, and leave a heart.

**Narrator:** Now the person knows that it was read, and not forgotten.

*Nothing to say*

### Scene 3: It goes wrong

**Narrator:** The answerer falls over halfway.

**Flow:** My note stays, but it says something else now: a red cross, and that the agent's run failed. The question gets a
puzzled face.

**Person:** And what exactly happened?

**Flow:** That is behind the link. I don't repeat here what the answerer said last, since anybody could have put it in its
mouth.

*The step fails, The round fails*

## A round

```mermaid
sequenceDiagram
  actor P as Person
  participant I as Issue
  participant F as Flow discuss
  participant S as Step discuss
  P->>I: a comment
  F->>I: 👀 on it
  F->>S: starts its run
  F->>I: the placeholder, which links the run
  S-->>F: ends
  alt something to say
    F->>I: the answer, as a new comment
    F->>I: deletes the placeholder, 👍
  else nothing to say
    F->>I: deletes the placeholder, ❤
  else the round failed
    F->>I: ❌ and what went wrong, in the placeholder, 😕
  end
```

## Choices

- **The answer is a new comment, and the placeholder is deleted.** People report that GitHub sends nothing when a comment is
  edited, and its documentation doesn't say that it would. A round therefore notifies twice: of the placeholder and of the
  answer. The first notification then leads to a comment that is gone, but still to the right issue.
- **The placeholder links the step's run, not the flow's job.** The step's run is where the agent's work shows. It exists some
  seconds after 👀, so the placeholder comes that much later.
- **A failure edits the placeholder,** so that nothing is left over that says that somebody is still at work. It is silent for
  that reason; a new comment instead would be heard, at the cost of one more notification.
