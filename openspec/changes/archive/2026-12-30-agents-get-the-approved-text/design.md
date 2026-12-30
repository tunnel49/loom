## Summary

In some of our projects, a Task is built only after an admin or a maintainer has approved it, and the approval is signed together with a copy of the
Task. But so far the agents don't read that copy. They read the Task as it is at that moment, so words that somebody added after the approval reach
them too. From now on, the agents that build, correct and review such a Task are told exactly what was approved: the title, the text, and what the
Task changes in the specifications. A later edit changes nothing for them, and it no longer stops a build either. Projects without signed Tasks stay
as they are. So what could go wrong? If you improve a Task after its approval and forget to approve it again, the agents work from the old text. And
the workflow has to hand the signed copy to our code, with four lines that a person adds before the merge. If they are forgotten, every agent run
stops with a clear message, in all our projects, until the lines are there. The agents are told the approved change to the specifications, but
nothing puts its files into the pull request yet. So you say yes to this: what was approved is what the agents get, and nothing else of the Task.

## Where the text comes from

```mermaid
flowchart TD
    prepare["The job prepare"] --> needed{"Does this Step need<br/>a signed copy?"}
    needed -- "yes" --> copy{"Is it there?"}
    copy -- "yes" --> approved["Title, text and change<br/>from the signed copy"]
    copy -- "no" --> stop(["The Step fails and says why"])
    needed -- "no" --> issue["The issue as it is now, or<br/>the OpenSpec change it names"]
    needed -- "not told" --> stop
    approved --> agent["The agent is told it"]
    issue --> agent
```

## Choices

- **A job that isn't told whether a copy is needed stops.** Going on as before would give an agent of a signed Task the unapproved text without anybody
  noticing, if a line in the workflow is missing.
- **An OpenSpec change that a signed Task names is ignored, and doesn't stop the Step.** The approval covers the copy, and not files on `main`. The name
  stays visible to the agent as part of the text.
