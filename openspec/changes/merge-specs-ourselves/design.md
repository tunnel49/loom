## Summary

When the factory has built a change, it also writes the change into our specs. The specs then say what the code does. Today it
borrows a tool for that. It downloads the tool every time, locks it in a container because it is somebody else's code, and lets
it move a few paragraphs. That is a lot of machinery for a little cutting and pasting. So what changes? The factory does the
cutting and pasting itself. The specs look the same afterwards, and we write changes as we always did. What if a change doesn't
fit, because it rewrites a rule that isn't there? Then the factory leaves the specs alone and tells you why, as it does today.
So what could go wrong? Our own code could merge something wrongly, and the specs would say something that nobody decided. You
would see that in the pull request, next to the code. If you say yes, a download that fails can no longer leave a finished change
lying around, and we look after a small piece of code of our own.

## Script

Setting: the last desk of the factory, where a finished change is put into the book of rules before it goes out.

Actors: Narrator; Clerk, who keeps the book; Owner, who decides what goes out.

### Scene 1: No more borrowing

**Narrator:** A change is done, and all its tasks are ticked.

**Clerk:** I used to send out for a machine, and wait for it. Now I take the scissors. This rule is new, so it goes at the end.
This one has a new text, so it goes where the old one was. The rest I don't touch.

**Owner:** And the change itself?

**Clerk:** Is in the archive, with today's date on it.

*A change that is done; Added, modified and removed; Nothing to fetch or run*

### Scene 2: A rule that isn't there

**Clerk:** This change has a new text for a rule about long lists. The book has no such rule.

**Owner:** What did you do with the other half, which did fit?

**Clerk:** Nothing. I put in all of a change or none of it. The code goes out, and a note on it says which rule I couldn't find.

*A requirement that the spec doesn't have; One of two specs doesn't fit*

### Scene 3: Something is missing

**Clerk:** The old rule had two examples. The new text has one.

**Owner:** Maybe we wanted that.

**Clerk:** Maybe somebody forgot it. I can't tell, so I leave it and say which one is missing. Whoever means it takes the old rule
out and puts a new one in, under another name.

*A scenario is left out*

## What finalize talks to

```mermaid
flowchart LR
  subgraph today [Today]
    f1[finalize] -->|installs OpenSpec| npm[(npm)]
    f1 -->|pulls an image| hub[(Docker Hub)]
    f1 -->|runs OpenSpec in| box[container]
    box -->|merges and archives| s1[(specs and changes)]
  end
  subgraph after [After this change]
    f2[finalize] -->|merges and archives| s2[(specs and changes)]
  end
```

## Choices

- **A renamed requirement has to keep its scenarios too.** OpenSpec seems to let one go there, and one past change used that. It is
  the same loss whatever the requirement is called, and there is another way to drop a scenario on purpose.
- **A new spec without a Purpose is refused.** ci refuses such a spec, so merging it would only move the failure to a pull request
  that nobody but a person can put right.
- **A part that can't be read as a change is refused.** Passed over, its requirements would go to the archive without ever being in a
  spec, and nobody would be told.
- **Finalize doesn't check the specs' form.** That is ci's check, which the next Task is about.
