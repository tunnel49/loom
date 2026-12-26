## Summary

When the reviewers find a serious fault, a conversation opens, and the change waits until somebody closes it. The factory can
already repair the fault. But closing the conversation is still up to you, even when there is nothing left to decide. And there are
many, because the reviewers often see the same thing. So what changes? The factory answers in each conversation. If it
repaired the fault, it says how, and closes it. If it thinks the reviewer is wrong, or that the choice is yours, it says why, and
leaves it open. So what is still open is what needs you. Can it close something that you wrote in? No, never. So what
could go wrong? The factory may believe that it repaired something when it didn't. Then the reviewers, who look again, open
a new conversation about it. If you say yes, the factory may close its own reviewers' conversations without asking you.

## Script

Setting: the reviewers have opened three conversations on a change, and the factory has just tried to repair it.

Actors: Narrator; Reviewer, who looks for faults; Fixer, who repairs the change; Owner, who decides.

### Scene 1: Nothing left to decide

**Reviewer:** An empty file makes this fail.

**Fixer:** It doesn't any more, and there is a test for it. I close this.

**Narrator:** The owner never had to look at it.

*A fixed thread*

### Scene 2: The fixer disagrees

**Reviewer:** This has to work without a network too.

**Fixer:** The approved design says that it needs one. I leave this open, because it isn't mine to decide.

**Owner:** The design is right. I close it.

*A thread for a person*

### Scene 3: The owner was here first

**Reviewer:** This name says the opposite of what it does.

**Owner:** True. Find a better one.

**Fixer:** I did, and I say which. But you wrote here, so you close it.

*A thread that a person wrote in*

### Scene 4: It wasn't fixed

**Fixer:** The long list works now. I close this.

**Reviewer:** I look at the change as if for the first time. A long list still fails.

**Narrator:** So there is a new conversation, and the change waits again.

*A fixed thread*

## A thread's way

```mermaid
stateDiagram-v2
  [*] --> Open: a reviewer finds a fault
  Open --> Resolved: fixed, answered by the factory
  Open --> Waits: answered, for a person
  Waits --> Resolved: a person resolves it
  Resolved --> [*]: the reviewers find nothing more
  Resolved --> Open: a new thread, the fault is still there
```

## Choices

- **Resolved when the fix is pushed, and not after the next review.** Waiting for the review would be safer. But the reviewers
  aren't told of old findings, so none of them can say that a certain one is gone.
- **A thread that a person wrote in stays open, also when it is fixed.** They may have asked for something that the agent didn't
  understand. It costs them one click.
