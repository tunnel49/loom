# Every changed line of code is run by a test, with no exemptions

**Decided:** a pull request that changes a line of Go code that no test runs isn't merged. No comment, setting or list
exempts a line. Only a whole adapter, a package that just carries messages, may be left out one day, after the serious review
that [weave#76](https://github.com/tunnel49/weave/issues/76) describes.

**For your change**
- Write a test that runs each line you change, the handling of errors included. Where none can, change the code so that the line goes.
- Let `main` only call the package's `Main`: such a `main` isn't counted.
- Check in the tests what the line does. That a test ran it proves nothing more.

**Turned down**
- A percentage: at 80%, none of ten pull requests with untested lines would have been stopped.
- A comment that exempts a line: an agent would use it instead of writing the test.
- A list of the lines for a person to read: it adds to reviews and stops nothing.

**Look again when** the first adapter is there, or when tests are written that run lines and check nothing.

**Evidence:** 2026-12-28, ten merged pull requests in loom had 116 new lines that no test ran, and in two of them a fault sat
there. 107 only needed a test, 8 could go from the code, and one was a `main` that isn't counted.
[loom#502](https://github.com/tunnel49/loom/issues/502) builds the check, and
[loom#506](https://github.com/tunnel49/loom/issues/506) starts it on pull requests.
