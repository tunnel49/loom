## Summary

When the factory has repaired a change, it says itself which of the reviewers' findings are solved, and closes them. Nobody is
asked to check that. With this Change, a reviewer can be given what it needs for the check: the repair on its own, beside the whole change,
and the findings that were open when the repair began. It isn't told which of them the factory calls solved, so that it judges for
itself. Nothing looks different at first, because no reviewer asks for this yet. The one that will comes separately. What could go wrong?
GitHub doesn't say when a finding was closed, so we go by the answer that the factory leaves in each one it closes. If a person closes a finding
before the factory has answered in it, the reviewer doesn't hear of it. If you say yes, you say yes to that gap, and to a
reviewer that doesn't start when GitHub won't give the findings.

## Choices

- **Going by the fix's answers, and not by a list that `fix` hands on.** A list of what its agent was told would have no gap. But a review is
  started with only a Step, a repository, an issue and a commit, so a list would need a place to be kept and a workflow that reads it.
- **Nothing is said of which findings are closed.** It would give away what the fix's agent answered.
- **One setting for both.** The findings say what to look for in the fix, and nobody needs one without the other.
