## Summary

When you ask the factory for a design and it writes none, you should find out why, in the place where you asked. Today the
issue stays silent. The factory's agent often has a good reason, such as a missing decision, but it stands at the end of a log
where nobody looks. With this change, the factory writes a comment on the issue, with the agent's own words, and mentions you
so that you are told. You answer there, and the factory tries again with your answer. And if the run simply broke? Then the
comment says that, and links the run. So what could go wrong? The agent's text could mention other people or point at other
issues. So it is shown as plain text, and nobody but you is mentioned. If you say yes, you get one comment for each try that
gave no design, the agent's reason is public, and your answer is enough to go on.

## Script

Setting: a Task on loom, with the label that asks the factory for a design.

Actors: Narrator; Propose, the step whose agent writes the design; Flow, the part of the factory that runs that step; Owner.

### Scene 1: The agent has a reason

**Propose:** I wrote no design. This Task takes two changes, and here is how I would split it.

**Flow:** I put those words in a comment on the Task, and mention the owner.

**Owner:** Then I make it two Tasks.

*The agent says why, Started for someone*

### Scene 2: The owner decides

**Propose:** I wrote no design. The Task doesn't say what happens to files that are there already, and that has to be decided.

**Owner:** Leave them as they are.

**Flow:** I put eyes on that answer and start Propose again.

**Propose:** Now I know. Here is the design, and it leaves those files alone.

*The person decides*

### Scene 3: The step breaks down

**Narrator:** This time the step stops halfway, and there is no reason from the agent.

**Flow:** I comment that there is no design because the step failed, and I link its run.

*The step breaks down*

## A try without a design

```mermaid
sequenceDiagram
  actor P as Who asked
  participant I as Issue
  participant F as Flow propose
  participant S as Step propose
  P->>F: asks, by the label or by hand
  F->>S: runs it once
  alt a design
    S-->>F: a pull request
  else the agent wrote nothing
    S-->>F: failed, with the agent's reason
    F->>I: the reason, which mentions who asked
  else the step broke down
    S-->>F: failed
    F->>I: that it failed, with a link to the run
  end
  P->>I: answers there
  I->>F: starts it again, with the answer
```

## Choices

- **The reason leaves in an artifact of its own.** The flow could look for it in the job's log, but there it is one line in the
  agent's raw output, in a form that isn't ours. An error message on the run page is another way out, but it is cut short, and
  the run page is to say what it says today.
- **A person's own start counts before the name that a workflow gives.** So nobody can start a run by hand and have the factory
  call somebody else.
- **No comment when the flow is cancelled.** A discussion's round does say so. Here somebody stopped the flow in Temporal, and a
  run that was stopped too late may have opened its pull request after all, so that "no design" would be wrong.
- **The discussion's agent is given the comment.** It leaves out what `github-actions[bot]` writes, unless it is an answer.
  Without this, a person would answer a reason that the agent has never seen.
- **An answer below the reason starts the design again, and not a round of the discussion.** The factory asked, so the answer is
  for the one who asked. If it was a question in return, Propose writes nothing once more and its reason can say why. Once there
  is a design, comments are answered as usual.

## Risks

- The step can fail after it has opened its pull request, when it can't hand on which one it is. The comment then says that
  there is no design, as the run page does today. → Accepted. It is rare, and the pull request is there to see.
