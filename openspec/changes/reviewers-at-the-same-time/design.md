## Summary

When the factory has built something, a few reviewers look at it before you do. Today they stand in line. The first one reads
and writes down what it found, and only then does the next one begin. Why? Because there used to be a single desk for all of
them. Now everyone has a desk, but they still stand in line. With this change they all sit down at once, and you wait only for
the slowest. Do they miss anything that way? No, because none of them ever read what the others wrote. So what could go wrong?
They all draw on the same allowance. If it runs out while they are reading, they all stop together, and all start again later.
Before, that would have hit only one. And one that falls over still leaves the others alone. If you say yes, you get the same
reviews as today, only sooner.

## Script

Setting: the factory has just finished a change. The reviewers are waiting to read it.

Actors: Narrator; Builder, who wrote the change; Quick and Thorough, two reviewers; Owner, who decides.

### Scene 1: Together

**Builder:** I'm done. Here is the change, one copy for each of you.

**Quick:** Read it. Two small things, and I've written them down.

**Owner:** Can I begin to repair them?

**Narrator:** Not yet. Thorough is still reading, and would then be looking at something old.

**Thorough:** Now I'm done too. One thing that has to be put right.

**Narrator:** On the page they stand in their usual order, and not in the order in which they finished.

*Two reviewers, The second reviewer ends first*

### Scene 2: One falls over

**Narrator:** Quick never gets to the end.

**Thorough:** I didn't notice. I just read on.

**Owner:** So I have one review, and a note that says who is missing and why.

*One of two reviews fails*

### Scene 3: The allowance runs out

**Quick:** I've been stopped. Nothing left for today?

**Thorough:** Me too, in the middle of a sentence.

**Narrator:** In an hour there is more. Both wait, and the page says until when. Then each begins again from the top, once.

*Claude's limit stops two reviews, A build with several reviews*

### Scene 4: Never mind

**Owner:** Stop, I don't need this change any more.

**Narrator:** Both reviewers are told to stop. The factory takes on its next work only once both have really gone.

*The build is cancelled during its review*

## The order of events

```mermaid
sequenceDiagram
  participant F as Flow
  participant A as review
  participant B as review-two
  participant P as Pull request
  par all at once
    F->>A: starts its run
    A->>P: its findings
    A-->>F: ended
  and
    F->>B: starts its run
    B->>P: its findings
    B-->>F: ended
  end
  Note over F: ends once all have ended,<br/>with the results by name
```

## Choices

- **The flow `fix` too.** The Task names `build` and `review`. But the spec of `fix` has its commit reviewed as a build does, and
  both use the same code. Keeping the line for `fix` alone would take code of its own.
- **Each waits for Claude's limit by itself.** One wait for all of them would hold up a reviewer that wasn't stopped.
- **Nothing for flows that are open.** Temporal could tell old flows from new ones in the code. That code would stay for a case
  that merging at a quiet moment avoids, as with earlier changes of this kind.
