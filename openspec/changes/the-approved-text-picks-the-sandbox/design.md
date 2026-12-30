## Summary

A Task can say what kind of code it changes, for example Rust, and that line decides which sandbox its agent works in. In projects where a Task needs a
signed approval, the agent already reads the approved text. But the sandbox is still chosen by the Task as it is right now. So if somebody edits that one
line after the approval, the agent ends up in the wrong place, and nobody approved that. From now on the approved text decides this too. And if the
signed copy is missing, nothing starts, and the page of the run says why. Projects without signed Tasks stay as they are. So what could go wrong?
The workflow has to hand the signed copy to our code, with two lines that a person adds before the merge. If they are forgotten, every build stops
with a clear message, in all our projects, until the lines are there. And if somebody approves a Task again, with another kind of code, while its
build is under way, that build keeps the sandbox of the earlier approval, and may have to be started again. So you say yes to this: what
was approved when a build started decides where its agent works.

## A flow that was left

```mermaid
sequenceDiagram
  participant J1 as Job for Task 93
  participant T as Temporal
  participant J2 as Job for Task 95
  J1->>T: starts the flow for 93, with what its approved text says
  Note over J1: the job is lost
  J2->>T: which flow is open?
  T->>J2: the one for 93, with what it was started with
  J2->>J2: starts the Step for 93 in the sandbox approved for 93
  J2->>T: starts the flow for 95, with what its approved text says
  J2->>J2: starts the Step for 95 in the sandbox approved for 95
```

## Choices

- **The flow carries what was approved from its start.** The other way is that whichever job goes on with the flow fetches the signed copy of that flow's
  Task again. That would always be the newest approval, but it is a second place that gets signed copies and can fail at it, for a job that is
  rarely lost.
- **What gets past this:** the job `prepare` of a Step asks anew whether a signature is needed and takes the newest copy. So when a Task is approved
  again, or its repository begins to need signatures, while a flow is open, the agent can be told a newer text than the one that picked its sandbox.
  The sandbox is still one that loom's `main` defines, and what comes of it is still reviewed.
- **A flow that isn't told whether a signature is needed stops,** as `prepare` does. Going on with the issue would hide a forgotten line in the workflow.
