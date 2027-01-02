## Summary

Loom's specifications lose eleven scenarios that describe nothing a user of loom can observe. They are about loom's own tests, about
pinned versions, or about what is in the image that agents work in. The checks behind them all stay, and a new page lists each scenario with
its reason. What could go wrong? Once this is built, no specification says that a download for the image has to be the pinned one. Only the
tests and their comments do, so someone who takes out such a test breaks no specification. If you say yes, you accept that, and you agree
with the list. If you want to keep one of the eleven, say which before you approve this.

## Choices

- **An agent at work counts as a user.** What it can do in its container, such as running Rust's tools, `jq` or `openspec`, therefore stays. So
  does "The other tools in the image for Rust", which comes closest to a list of what is in an image.
- **What a run does with a pin stays.** The act job refuses another release of gVisor and an image from elsewhere, and a recording refuses another
  voice model. Each shows in a run that someone started.
- **The specs of the tools for working on loom stay:** the linters, the spec runner and the check for untested lines. Whoever writes code for
  loom uses them and sees what they say. The spec runner is the closest call, since only loom's own tests use it.
- **A page of its own holds the list.** The pull request's text would be harder to find, and the page on the sandbox is about how things are now.
