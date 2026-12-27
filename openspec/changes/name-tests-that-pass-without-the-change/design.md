## Summary

We want to know whether a new test really shows the change that it came with. The factory's agents write a change and its
tests together, and all of them pass. But a test that would also have passed on the old code doesn't show that anything
changed. Today only a careful reader notices. With this change, a program runs the new tests on the old code, and the run page
names those that pass there. When a pull request repairs a fault and no test fails without the repair, the page says that too.
Does it stop the merge? No. Some tests rightly pass on the old code, so it only tells you. So what could go wrong? A test that
uses a new function can't run on the old code at all, so the program can't judge it. Those tests get a list of their own, and we
don't know yet how long it will be. If you say yes, you get a hint for your review.

## Script

Setting: pull requests that change a program which greets people.

Actors: Narrator; New-tests, the program that tries new tests on the old code; Owner, who reviews.

### Scene 1: One of two tests shows the change

**Narrator:** A pull request changes the greeting to hello, and adds two tests.

**New-tests:** On the old code the first one fails, and the second one passes. I name the second.

**Owner:** It only checks that there is a greeting at all. So the first one is the test of this change.

*A new test that passes beside one that fails*, *Every new test fails without the change*

### Scene 2: A test that can't run on the old code

**Narrator:** Another pull request adds a function for saying goodbye, and a test of it.

**New-tests:** The old code doesn't have that function, so the test doesn't compile there. I put it on the second list, and
still run the others.

*A test of a new function*, *A test that skips itself*

### Scene 3: A repair without a test

**Narrator:** A third pull request repairs a greeting without a name.

**New-tests:** No test fails without the repair. I say so on the run page.

**Owner:** Then I ask for one before I approve it.

*A fix with no test*, *A fix that adds a case to a test*, *A fix whose test doesn't compile without it*

## Choices

- **A fix without a test is named, and doesn't stop the merge.** We don't know yet how often it would be wrong. Making it
  strict is a change of its own, once the reports have been seen for a while.
- **Each test is tried alone, not its whole package.** Go builds a package's tests together, so one test of a new function
  would otherwise move all its neighbours to the list that says little, and a test that shows nothing would be missed there.
  It is the largest part of the work.
- **A changed test counts for a fix.** Many of our tests go through a list of cases, and a problem that was found can become
  one more case there. A changed test that passes on the old code isn't listed, since most of them do.
