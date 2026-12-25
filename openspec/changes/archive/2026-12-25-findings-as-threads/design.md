## Summary

When the reviewers read a change today, they leave one long comment. You can read it, but nothing waits for it. A real fault
can sit in that comment while the change goes in. So what's different now? Each fault gets a small conversation of its own,
right where it is in the code. And the change can't go in while one of them is open. Somebody has to fix it, or say why
not, and then close it. Does everything the reviewers say hold things up? No. Only what must be fixed, and what needs a
fix soon. The rest is only counted. So what could go wrong? Two reviewers often find the same fault, and then
you close it twice. And whoever wrote the code can still close a conversation without doing anything, because nothing checks
that yet. If you say yes, no serious finding slips past just because nobody looked.

## Script

Setting: the factory has written a change, and the reviewers have looked at it.

Actors: Narrator; Reviewer, who looks for faults; Builder, who looks after the change; GitHub, which decides whether it may go in.

### Scene 1: A fault holds the change

**Reviewer:** This will fail the first time it runs for real. I put that on the line where it happens.

**Builder:** The tests are green, and I have my approval. Let it in.

**GitHub:** No. One conversation is still open.

**Builder:** Then I fix it, say what I did, and close the conversation.

**GitHub:** Now it can go in.

*A finding on a changed line*

### Scene 2: The fault is somewhere else

**Reviewer:** This change breaks a file that it doesn't touch.

**GitHub:** I can't put a conversation there. That file isn't part of the change.

**Reviewer:** Then put it on the first file that is, and I say in it where the fault really is.

*A finding in another file, A finding away from the change*

### Scene 3: No conversation at all

**Narrator:** GitHub has a bad moment, and takes one conversation but not the other.

**Reviewer:** Then the second one goes in my comment, as before, with a warning on the page of my run. It holds nothing up, but it isn't lost.

*GitHub refuses a thread*

## A finding's way

```mermaid
flowchart LR
  review["Reviewer hands back a finding"] --> weight{"block or soon?"}
  weight -- no --> count["Counted in the comment"]
  weight -- yes --> thread["Thread on the pull request"]
  thread -- "GitHub refuses it" --> text["Text in the comment"]
  thread --> dealt["Fixed or answered, then resolved"]
  dealt --> merge["The merge can go on"]
```

## Choices

- **`soon` holds the merge too.** By its own wording such a fault can merge and be fixed soon after. But the reviewers often
  disagree on the weight of one and the same fault, and an answer with a link to an issue is enough to go on.
- **The same fault from two reviewers is two threads.** Putting them together takes understanding, or a guess by line number
  that could hide a second fault. Closing one more thread costs little.
- **A thread for each finding, and no review that asks for changes.** Such a review is one state for all findings together, and
  the same reviewer has to withdraw it.
