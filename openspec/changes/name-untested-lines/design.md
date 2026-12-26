## Summary

When somebody changes our code, the tests run, and all we hear is that they passed. But did they ever touch the lines that
were changed? Today nobody says. Whoever reviews the change has to work it out by hand, or trust that it is fine. With this
change there is a small command that says it. It compares what was changed with what the tests ran, and lists the changed
lines that no test runs. Does a long list stop anything? No. It is information, and the command succeeds however long the
list is. So what could go wrong? A line that a test runs isn't always a line that a test checks, so an empty list is no
proof that all is well. And nothing starts the command yet. That comes in a change of its own. If you say yes, we get
the command, and the next step can show its list on each pull request.

## Script

Setting: a change to the code is ready, and its tests have passed.

Actors: Narrator; Builder, who wrote the change; Lister, the new command; Owner, who reviews.

### Scene 1: A line that was forgotten

**Builder:** All tests pass.

**Lister:** They do. But two of the lines you changed were never run by any of them. Here is the file, and here are the lines.

**Owner:** Then I know where to look first.

*A changed line that no test runs*

### Scene 2: Nothing to list

**Lister:** The tests ran every line you changed. My list is empty, and the total is zero.

**Owner:** So the tests are good?

**Lister:** I can't tell you that. I only know that they came past.

*Tests run every changed line*

### Scene 3: The record of the tests is missing

**Lister:** I was to read what the tests ran, and there is nothing in the file.

**Builder:** Then say that all is well.

**Lister:** No. I stop, and say which file it is and what is wrong with it. An empty list would look like good news.

*Input that can't be read*
