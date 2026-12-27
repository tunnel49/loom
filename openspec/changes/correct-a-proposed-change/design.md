## Summary

We want to correct a proposed change by talking about it, on the pull request where it is read. Today nobody in the factory
reads what you write there. So somebody rewrites the proposal by hand, or starts over and loses what was said. With this
change, you start a correction, and an agent takes the proposal as it stands, reads the comments, and changes what was agreed.
It also writes down the reason, because the agent that builds the change never sees the comments. Can a corrected proposal be
merged without you? No. A new version needs a new approval. So what could go wrong? The agent could take a loose thought for an
agreement. So it reports what it changed, and what it left alone. The recording isn't made again either, so after a correction
you have to read the design. If you say yes, a proposal that is nearly right no longer has to be written again.

## Script

Setting: a pull request with a proposed change for a small tool that counts lines.

Actors: Narrator; Owner; Colleague, who also reads the proposal; Correct, the factory's new step.

### Scene 1: Something is agreed

**Colleague:** The tool skips empty lines. People will compare it with the old one, which counts them.

**Owner:** Agreed. Count them.

**Correct:** The proposal now says that empty lines count, and why. The scenario and the task list say the same. I have added a
commit to the pull request.

*What is said on the pull request*, *A correction on a pull request*

### Scene 2: Nothing is agreed yet

**Colleague:** Should it read several files at once?

**Owner:** I don't know yet.

**Correct:** That is a question without an answer. I change nothing, and report the question.

*Told to leave open what is open*, *The agent changes nothing*

### Scene 3: The pull request changes while the agent works

**Narrator:** The owner edits a line by hand while the step runs.

**Correct:** The proposal isn't the one that I started from, so I add no commit. The step fails and says so.

*The proposal moved or was closed in the meantime*

## A proposal's way

```mermaid
stateDiagram-v2
  [*] --> Proposed: propose opens the pull request
  Proposed --> Discussed: people write on it
  Discussed --> Proposed: correct adds a commit, approvals are dismissed
  Discussed --> Discussed: nothing agreed, nothing changed
  Proposed --> Approved: a person approves the newest commit
  Approved --> [*]: merged, and then built
```

## Choices

- **A step of its own, and not `propose` on its own pull request.** With `propose`, the recording would be asked for again without a
  change to a workflow. But its instructions would then have to cover two jobs, and what the step does would depend on what is open
  on GitHub when it starts. `implement` and `fix` are two steps for the same reason.
- **A person starts it.** The discussion that could start it isn't built. When it is, it starts this same flow.
- **What the agent is told goes by the rules of `fix`.** All comments, also the older ones, would give it more context. But
  it would have to tell what has been dealt with from what hasn't, and might bring back something that was dropped since. The price is
  that a remark made while the agent works has to be made again.
- **Failed checks are told too, as to `fix`.** The agent that wrote the proposal can't run OpenSpec's validation, so a proposal that
  fails it is one that this step can put right.

## The cases the instructions were written to

None has been run: that takes the real model.

| Situation | What the agent has to do |
|---|---|
| Two people agree on something other than the proposal says | Change the proposal, specs and task list to it, and give the reason in the proposal |
| A remark that changes what the design says aloud | Change `design.md` too |
| A question that nobody has answered | Leave the proposal alone and report the question |
| One thing agreed, and another still open | Do the first and report the second |
| A wish that takes another Task | Leave it alone and report it |
| A reason given only in the discussion | Write it into the proposal, without pointing to the discussion |
