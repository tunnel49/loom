## Summary

We want no new code to reach the main branch unless a test has run it. Today our checks run the tests, and say nothing about the code that
no test touches. Mostly that is the handling of errors, and more than once a real fault was hiding there. So what changes? A small program
compares two things: what a pull request changed, and what the tests ran. Every changed line that was never run is named, and the program
fails. Can a line be excused? No. If a test can reach it, somebody writes that test. If none can, the code is changed until the line is
gone. What could go wrong? A test can run a line and check nothing, and the program won't notice. It is also strict, so some pull requests
will need another round. And nothing is stopped yet, because our checks start the program only in a later step. What you say yes to is the
rule itself: every changed line counts, and there is no way around it.

## Script

Setting: a pull request in loom, once the checks start the program.

Actors: Narrator; Check, the new program; Agent, who fixes the pull request.

### Scene 1: An error that no test causes

**Narrator:** A pull request adds a function that reads a file. The tests pass.

**Check:** They never run the line that hands back the error. I name the file and the line, and I fail.

**Agent:** I write a test in which the file is missing. Now the line runs.

**Check:** Tests run every changed line.

*A changed line without a test. Tests run every changed line*

### Scene 2: A line that nothing can reach

**Check:** No test runs this line either.

**Agent:** None can. This error never happens. May I mark the line as an exception?

**Check:** A comment changes nothing for me.

**Agent:** Then I rewrite the code so that it doesn't need the line.

*A comment that asks to be left out*

### Scene 3: A file that was never measured

**Check:** This function is in a file that the tests' build leaves out. Nobody measured it, so for me it wasn't run.

**Agent:** I see what keeps it out. I put that right, and then I test it.

*A file that the tests' build leaves out*

## Choices

- **Code that is in no profile counts as not run.** Passing over it would be simpler, but a build tag, a `go.mod` or a `//line` comment would
  then leave code out, and the agent can write all three.
- **The program reads the source too.** The profile and the diff alone can't tell a comment inside a block from code, or what a `main` does.
- **`main` has to call a function that is named `Main`.** Any single call would do for the rule's purpose, but one name is easy to check and is
  what loom's commands do, but for three.
- **The diff has to fit the files.** With a diff of another commit the numbers would point at the wrong lines, and the check could pass by
  accident.
