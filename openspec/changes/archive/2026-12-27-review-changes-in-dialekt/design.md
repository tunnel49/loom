## Summary

The factory is about to write a new language, called dialekt. Other projects will use it to check their own work. So a mistake
in it is worse than most, because it can hide mistakes everywhere else. And today, nobody would look. When the factory builds
something for Loom, a group of reviewers reads it before you do. For dialekt they wouldn't come, and its work wouldn't show on
our board either. Why not? Because both go by a list, and dialekt is on neither. This change puts it on both. So what could go
wrong? The reviewers can read the new code, but at first they can't run its tests, so they may miss something. Each job in
dialekt also takes longer. And whatever the reviewers find, anyone can read. If you say yes, you say yes to that too.

## Script

Setting: the factory has just finished its first piece of dialekt.

Actors: Narrator; Builder, who writes the code; Reviewer, who looks for faults; Helper, which keeps the board; Owner, who decides.

### Scene 1: Somebody looks

**Builder:** The first piece is done. Before, I would have handed it straight to the owner.

**Reviewer:** Now it comes past me. This check says yes to an empty file, and it should say no.

**Owner:** That would have hidden a mistake in every project that uses it. Good that I know before I decide.

*A review with findings*

### Scene 2: A reviewer doesn't come

**Narrator:** One of the reviewers never gets started.

**Builder:** Is my work lost?

**Narrator:** No. The others read it, and the page of the build says who is missing.

**Reviewer:** I read it, but I couldn't run its tests. The tools for that aren't here yet.

*One of two reviews fails*

### Scene 3: The board

**Owner:** Somebody wrote down a wish for dialekt. Where do I see it?

**Helper:** On the board, with everything else. I found it on my last round, and put it in the backlog.

*An issue that intake adds*
