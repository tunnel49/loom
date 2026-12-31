## Summary

Loom's own test suites run once for each change instead of twice. The second run was inside the agents' container, to show that
the tools there work, and it took longer than everything else. What could go wrong: a new test may need something that the container
doesn't have, and that shows only when an agent next runs it. If you say yes, you accept that.
