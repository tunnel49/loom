## Summary

We want the factory to build software in Rust, and not only in Go. For that it gets a second build workflow, with a sandbox of
its own that has Rust's tools. So who decides which workflow builds a Task? The workflow does. A Task can say what kind of
code it changes, for example Rust, just as it says what has to be true when it is done. Each workflow's settings say which
kinds it takes. Does the Task know who builds it? No. It never names a workflow or a sandbox. What if it says nothing? Then it
counts as Go, like all the Tasks we have now. And if it says a kind that no workflow takes? Then nothing is built, and the run
says so. So what could go wrong? Someone can forget to say that a Task is about Rust. Then an agent looks at it with the tools
for Go, and that run is wasted. If you say yes, nothing looks different at first. The workflow for Rust comes with the next
two changes.

## Decisions

- **The workflow picks its Tasks, by the kind of code they change.** That is a fact about the work, whoever does it. So a
  workflow can be renamed, split or replaced, and no Task has to change.
- **It stands in the Task's text, under `## Code`.** "Type" is taken: on our issues it means Theme, Story or Task. The issue
  field Task kind says something else, whether a Task is a change, a chore or documentation, and work in Rust can be each of
  these. A new field could hold it, but the text is what a person approves, and a field could change after that.
- **One fact for now.** It is the least that the first Task in Rust needs. A Task can state more about its work once a workflow
  has to choose by it: each fact then gets a heading of its own, and a line in the workflow's settings.
- **Not by repository.** One can hold both Go and Rust. A Task that needs both is split, since a Task has one kind.
- **The reviews stay in the sandbox they have.** So the reviewers of a change in Rust read it, and can't run its tests. The
  agent that builds it runs them, and so does ci.
