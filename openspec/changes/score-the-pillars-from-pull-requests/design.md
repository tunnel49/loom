## Summary

How well does the factory do? We have pillars for that, and a score for each. But the scores were counted by hand, once, and by
evening they were old. If someone else counted again, would they get the same? Nobody knows. With this change a program does the
counting, by the rules we agreed on. It reads the pull requests of one week, and prints how many were good, out of how many, and the
score. Ask twice about the same week, and you should hear the same answer. So what could go wrong? GitHub only answers so many
questions an hour, and the count by hand asked far too many. So the program asks for a lot at once, and that way of asking hasn't
been tried on the real GitHub. If GitHub says no, you get no score at all, and you are told why. Half a count would look like a real
one, and that is worse. And the rules themselves? They only see what GitHub shows, so a number can be right and still miss something.
If you say yes, you say yes to the rules as they are written, to the new sentences that describe them, and to one run by hand
afterwards that compares the program with the first count.

## Script

Setting: the end of a week, in front of a pile of finished pull requests.

Actors: Narrator; Owner, who wants to know how the factory does; Counter, the new program; GitHub, which knows every pull request.

### Scene 1: A week is counted

**Owner:** How was the week?

**Counter:** GitHub, give me what was merged or closed, with files and reviews, as much as you can at once.

**GitHub:** Here is a big pile. And here is another.

**Counter:** The factory opened every piece of code that was merged. That is the best score. But most of the code it wrote was thrown
away, and that is a poor one. Building gets what lies between, closer to the poor one.

**Owner:** And trust?

**Counter:** I can only measure one thing there. One isn't enough for a score, so I give none.

*Two measured metrics and one*, *A week as large as the one counted by hand*

### Scene 2: Who wrote it?

**Counter:** The factory wrote this design, and Ada added a commit. So it didn't hold.

**Owner:** And that one? Ada has a commit there too.

**Counter:** She only brought the branch up to date. That doesn't count.

*Designs that held and that didn't*, *Main merged into the branch*

### Scene 3: GitHub has had enough

**Counter:** I have the pull requests. Now I need the issues they belong to.

**GitHub:** No. You have reached your limit.

**Counter:** Then I have no numbers for you. GitHub refused, and this is what it said.

**Owner:** Can't you show me what you have?

**Counter:** It would look like a whole week, and it isn't one.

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
