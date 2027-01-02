## Summary

After each run, the factory counts what Temporal charged for it, and files an issue when the cost passes a limit. This change takes
that report out, with its tests and its description, and puts nothing in its place. The factory's connection to Temporal stays as it is, and
so does the test server that other tests need. What could go wrong? The workflow that runs the report has to stop doing so first. If this is
merged before that, every run ends in an error. And from then on nobody is told when Temporal starts to cost money, or when its credit runs
out: whoever wants to know has to look at Temporal's own usage page. If you say yes, you accept that. You also take on a small job after the merge,
because the factory can't delete a description that has become empty. A person does that by hand.
