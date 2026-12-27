## Summary

We want you to get a built change sooner. When the factory has built one, four reviewers look at it, one after another, and that
is most of the time a build takes. On one of our pull requests they took about thirty-six minutes together. Why did they wait
for each other? Because the factory could only run one agent at a time. That limit is gone since today. So with this change the
reviewers all start at once, and you wait only for the slowest one: about fifteen minutes in that example. Do the reviews get
worse? No, because no reviewer reads what another one wrote. So what could go wrong? They all use the same limit at Claude. If
it is used up while they run, all four stop, and all four start from the beginning when it resets. Before, that hit only one of
them. If you say yes, you get the same reviews, only sooner.

## Script

Setting: the factory has just built a change and opened its pull request.

Actors: Narrator; Workflow, which starts the reviewers and follows them; Review and General review, two of the four reviewers.

### Scene 1: The reviewers start together

**Workflow:** The pull request is open. I start all the reviewers now, on the same commit.

**General review:** I'm done after six minutes, and my findings are on the pull request.

**Review:** I need fifteen. I didn't have to wait for the other one.

**Workflow:** The last one has ended, so the build has ended. Its page has a line for each reviewer.

*Two reviewers, The second reviewer ends first*

### Scene 2: One review fails

**Workflow:** The first review failed. The others go on to their end, and the page says which one is missing and why.

*One of two reviews fails*

### Scene 3: Claude's limit is used up

**Workflow:** Claude's limit has stopped two of the reviewers. It resets in an hour. I wait, and then I start each of the two once
more.

**Narrator:** Meanwhile Temporal's page shows which reviewers wait, and until when.

*Claude's limit stops two reviews, A build with several reviews*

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
