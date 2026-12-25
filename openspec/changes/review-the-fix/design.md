## Summary

When the factory builds a change, a few reviewers look at it afterwards. But when it repairs that change, nobody does. The
new code goes straight to you, and you have to see for yourself whether the repair works. Why does that matter? A repair
is new code too, and it can break something else. So what changes? After each repair, the same reviewers look again, just as
they do after a build. Do they know what they said the first time? No, and that is on purpose. They look with fresh eyes, so
a fault that is really gone stays gone, and one that isn't comes back. What could go wrong? If you told a reviewer that it
was mistaken, it may say the same thing once more. And it takes longer before the factory gets to its next job. If you say
yes, no code from the factory reaches you without a second look.

## Script

Setting: a change of the factory's has a fault, and somebody has asked the factory to repair it.

Actors: Narrator; Fixer, who repairs the change; Reviewer, who looks for faults; Owner, who decides.

### Scene 1: The repair holds

**Fixer:** The empty file works now, and there is a test for it.

**Reviewer:** I look at the whole change, as if for the first time. I find nothing.

**Owner:** Then I only have to decide whether I want it.

*A fix is reviewed*

### Scene 2: The repair breaks something else

**Fixer:** The long list is cut now.

**Reviewer:** It is cut in the middle of a word. I put that on the line where it happens.

**Narrator:** The repair stays where it is. But the change can't go in while that conversation is open.

*A fix is reviewed*

### Scene 3: A reviewer doesn't come

**Narrator:** One of the reviewers never gets started.

**Fixer:** My repair is done all the same.

**Narrator:** The others look at it, and the page of the run says who is missing.

*A review of the fix fails*
