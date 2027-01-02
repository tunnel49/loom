## Summary

Whoever starts a build can choose its tools. But a later correction of the finished work doesn't know of that choice and goes by the
text of the task, so it can get the wrong tools. With this change, the factory writes down which build workflow made a pull request, and every
correction of it runs there. Where is that written? In the name of the branch that the pull request comes from. The factory's own code makes
that name, and neither an edit of a text nor anything the agent writes can change it. If somebody asks for other tools in
a correction, nothing starts, and the page says what was asked for and what is on record. What could go wrong? If a workflow is
renamed or removed in our settings, the pull requests it built can't be corrected until it is back. And if a task is built again with
other tools while its first pull request is open, there are two pull requests, and one has to be closed before a correction. Until now that
second build failed at the end. If you say yes, you say yes to branch names that carry the workflow, and to a rule that every workflow
has a sandbox of its own.

## Choices

- **The branch's name, and not the commit's message.** A commit can't be edited either. But a pull request whose first commit was replaced
  by a forced push would look like one from before this, and go by the issue again without a word. The name also comes with the list of pull
  requests that the flow reads anyway, so there is no second answer of GitHub's that can be missing.
- **Not a comment, a label or the description.** People can edit those, and they come after the pull request, so one could be missing.
- **Not Temporal.** It forgets a flow some time after it has ended, and GitHub is the record of what was done.
- **The workflow is found by its sandbox.** Handing its name from the flow to the job that pushes takes new inputs in two workflow files,
  which a person has to write, and until then pull requests would have no record. The price is the rule that no two workflows share a
  sandbox. Two that did would differ only in the kinds of code they take. If that is ever wanted, the name has to be handed on, and the
  record stays as it is.
- **Without a record, a named workflow is still ignored.** There is nothing to compare it with, and the Task
  wants those pull requests to be fixed as today.
