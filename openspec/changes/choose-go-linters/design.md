## Summary

We want ci to find mistakes in our Go code that the tests don't show, such as an error that is dropped, or a function that has
grown too long to follow. Programs called linters look for such things. This change chooses which of them we use. Why not all?
Because together they report thousands of things in our code, nearly all of them a matter of taste. The ones we choose report
a few dozen at most. So what could go wrong? A linter can be wrong too. Then one line in the code excuses the finding, and
says why. The linters don't run on pull requests yet. They start in ci with the next change, and that one also deals with
what they find in our own code by then. If you say yes, the list of linters is settled.

## Script

Setting: the linters run on a pull request, once the next change is in.

Actors: Narrator; Linter, the program that runs the chosen linters; Author, who wrote the pull request.

### Scene 1: A function has grown too complex

**Narrator:** The pull request adds one more case to a long function.

**Linter:** This function is now over the limit. I look at all of the code and not only at the changed lines, or I would have
missed it.

**Author:** Then I split it.

*A function that is too complex*

### Scene 2: A finding is excused

**Linter:** This comparison misses an error that somebody has wrapped.

**Author:** Nobody wraps this one. I excuse the line.

**Linter:** The excuse gives no reason, so I report it.

**Narrator:** The author writes the reason beside it, and the check passes.

*An exemption that says too little. An exemption with a reason*

## Where the list applies

The list runs over all of the code and not only over what a pull request changes. Both were tried. With only the changed
lines, a function that was already there and grew from 37 to 47 was not reported, since the finding belongs to the
function's first line. The price is that everything the linters find in loom's code has to be dealt with before they can start in ci,
and that a new version of golangci-lint can find something in old code. The version is pinned, so that happens in the pull request that raises it.
