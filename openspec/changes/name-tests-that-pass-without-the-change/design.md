## Summary

When the factory changes something, it writes a test to show that the change works. But does the test show it? If it passes
on the old code as well, it proves nothing new, and today nobody notices, because everything is green. So what changes? A
small program takes the new tests and tries them on the old code. A test that passes there is named on the page of the run,
for you to look at. And when something was repaired, but no test fails without the repair, the page says that too. Does it
stop anything? No. Some tests rightly pass before the change, so the program only tells you. So what could go wrong? A test
that uses something brand new can't even start on the old code. That tells us little, so those tests get a list of their
own, and the list may be long. If you say yes, you say yes to a hint, not to a barrier.

## Script

Setting: a workshop where each change comes with tests, and yesterday's code is still on the shelf.

Actors: Narrator; Builder, who writes code and tests; Checker, a program that tries new tests on old code; Owner, who
decides what is merged.

### Scene 1: A test that proves nothing

**Builder:** My greeting now says hello. I wrote two tests, and both pass.

**Checker:** I try them on yesterday's code. The first one fails there, as it should. The second one passes.

**Owner:** What does the second one check?

**Builder:** Only that the greeting isn't silent. It never was.

**Owner:** Then it's harmless, but it doesn't show your change. Good to know.

*A new test that passes beside one that fails*, *Every new test fails without the change*

### Scene 2: A test that can't start

**Builder:** I taught the greeter to wave, and here is a test for waving.

**Checker:** Yesterday nobody could wave. Your test doesn't even start there, so I can't say if it's a good one. I put it on
a list of its own.

**Narrator:** It doesn't hold up the others. The tests beside it are still tried.

*A test of a new function*, *A test that skips itself*

### Scene 3: A repair without a test

**Builder:** I repaired the greeting.

**Checker:** No test fails without your repair. If it breaks again, nobody will hear of it. I write that on the page.

**Owner:** Do you stop the merge?

**Checker:** No. I tell you, and you decide.

*A fix with no test*, *A fix that adds a case to a test*, *A fix whose test doesn't compile without it*

### Scene 4: The old code is missing

**Checker:** I was given today's code and nothing from yesterday. I can't compare.

**Narrator:** An empty page would look like good news. So this time the program fails, and says why.

*A commit with nothing before it*

## Choices

- **A fix without a test is named, and doesn't stop the merge.** We don't know yet how often it would be wrong. Making it
  strict is a change of its own, once the reports have been seen for a while.
- **Each test is tried alone, not its whole package.** Go builds a package's tests together, so one test of a new function
  would otherwise move all its neighbours to the list that says little, and a test that shows nothing would be missed there.
  It is the largest part of the work.
- **A changed test counts for a fix.** Many of our tests go through a list of cases, and a problem that was found can become
  one more case there. A changed test that passes on the old code isn't listed, since most of them do.
