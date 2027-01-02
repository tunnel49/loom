## Summary

Whoever starts a build can choose its tools, by naming a build workflow. A later correction of the pull request doesn't know of that choice. It goes by
the text of the task, so it can get the wrong tools. With this change, the factory writes down which build workflow made a pull request, and every
correction of it runs in that one.

It is written in the name of the pull request's branch. The factory's own code makes that name, and neither an edited text nor the agent can change
it. If somebody asks for another workflow in a correction, nothing starts, and the page says what was asked for and what is on record.

Two things come with it. A workflow that is renamed or removed in our settings has to come back before the pull requests it built can be corrected. And
no two workflows can share a sandbox, since the factory finds the workflow by the sandbox that the build ran in.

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
