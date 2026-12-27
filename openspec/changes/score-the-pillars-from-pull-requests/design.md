## Summary

We want to know which part of the project is weakest, so that the effort goes there. The project has five pillars for that, and each
gets a score. Today a score means that someone counts by hand. That was done once, and the numbers are out of date a day later. Would a
second count give the same? Nobody can say. With this change a command does the counting, by the rules we agreed on. It reads the pull
requests of one week, and prints how many went well, out of how many, and the score. That is enough for two of the pillars, Intake and
Building. Trust gets its first metric, and the rest comes later. So what could go wrong? GitHub answers only so many requests an hour, and
the count by hand took too many. So the command asks for many things at once, and that way hasn't been tried on the real GitHub. If GitHub
refuses, there is no score at all, and the command says why. Half a count would look like a whole one. If you say yes, you say yes to the
rules as they are written here, to the new sentences that the tests are written in, and to one run afterwards that is compared with the
count by hand.

## Script

Setting: Sunday the 27th of December, a week in which 375 pull requests were merged.

Actors: the owner, the command, GitHub, and a narrator.

### Scene 1: A week is counted

**Owner:** How did last week go?

**Narrator:** The command asks GitHub for what was merged or closed that week, with files and reviews, many pull requests at a time.

**Command:** 204 of the merged pull requests changed code, and the factory wrote 63 of them. That is a two. It wrote seventy with code in all,
and twenty-eight were merged just as it wrote them. A two as well. So Building gets a two.

**Owner:** And Trust?

**Command:** A person approved every one of the 375, so its metric is a one. But that is the only one I can measure there, and a pillar needs
two. So Trust has no score yet.

*Two measured metrics and one*, *A week as large as the one counted by hand*

### Scene 2: What counts as unchanged

**Narrator:** The factory wrote a design, and a Claude session corrected it with a commit of its own. The design was merged.

**Command:** That one didn't hold as the factory wrote it.

**Narrator:** Another pull request was merged after the same session had only brought it up to date with main.

**Command:** That one held. Bringing in main changes nothing of what the factory wrote.

*Designs that held and that didn't*, *Main merged into the branch*

### Scene 3: GitHub's limit is reached

**Narrator:** The builds have used up most of the requests that GitHub allows in an hour. The command has the pull requests, and now asks for
their issues.

**GitHub:** API rate limit exceeded.

**Command:** I give no scores. GitHub refused, and this is what it said.

**Narrator:** The numbers it already had are not shown, since they would look like those of a whole week. The next run starts over.

*The limit is reached on the way*

## Choices

- **The week can be given.** Without that, nobody could count the first week again and compare. The start belongs to the week and the
  end doesn't, so two weeks in a row never count one pull request twice.
- **One refusal gives no numbers at all,** also when it touches only one repository or one metric. The Task allows no other way out for
  the limit, and a share without a repository isn't the agreed one.
- **At most 200 requests** is where "clearly fewer" is drawn. Counting the lists in pages of 50, one request for the commits of each of the
  factory's pull requests, and issues many at a time comes to about 130.
- **Commits may come one pull request at a time.** The count by hand did it that way, and whether the other way names an App as the
  author isn't known. Only the factory's own pull requests need it.
- **An issue that isn't there is no refusal.** One wrong number in an old text would otherwise stop every count of that week.
- **The sentences are many, 19.** The scenarios need to say who did what to a pull request, and no sentence did. They are in a section of
  their own, as those of `spec-runner` are.

## What the rules can't see

- A dismissed review has the same state whether it approved or asked for changes. Both count as an approval.
- A commit with two parents counts as a merge of `main`, whatever was merged, also when someone changed code while solving a conflict.
- A shell or Python script without an ending in its name isn't code here, and vendored code is.
