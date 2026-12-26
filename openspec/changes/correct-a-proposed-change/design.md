## Summary

When the factory proposes a change, you read it and decide. Often it is nearly right, and you write beside it what should be
different. But nobody in the factory reads that. So you rewrite the proposal yourself, or have a new one written by an agent
that never heard your objection. What changes? You ask for a correction, and an agent takes the proposal as it stands, reads
what was said about it, and corrects it in place. It writes down the reason too, because whoever builds the change never sees
the conversation. Can a corrected proposal slip past you? No. A new version needs a new yes. So what could go wrong? The agent
could take a passing thought for an agreement. That is why it reports what it changed, and what it left alone. And the design
isn't recorded again, so after a correction, read it instead of listening. If you say yes, you can talk a proposal into shape
instead of starting over.

## Script

Setting: the factory has proposed a small tool that counts words, and two people are reading the proposal.

Actors: Narrator; Owner, who decides; Colleague, who knows the old tool; Corrector, the factory's new step.

### Scene 1: An objection is taken up

**Colleague:** It skips empty lines. The old tool counts them, and people compare the two.

**Owner:** Agreed. Count them.

**Corrector:** The proposal now says that empty lines count, and why: because people compare it with the old tool. The
scenario and the task list say the same.

**Owner:** That is what I meant. Now I approve it.

*What is said on the pull request*, *A correction on a pull request*

### Scene 2: Nobody has decided yet

**Colleague:** Should it read several files at once?

**Owner:** I don't know. Let me think.

**Corrector:** I see a question and no answer. I change nothing, and say so.

**Narrator:** So the proposal stays as it was, and the run says that nothing was corrected.

*Told to leave open what is open*, *The agent changes nothing*

### Scene 3: Somebody was faster

**Narrator:** While the corrector is writing, the owner changes a line by hand.

**Corrector:** The proposal isn't the one I started from. I put nothing on top of it.

**Owner:** Then I ask once more, and write my remark again.

*The proposal moved or was closed in the meantime*

### Scene 4: The wrong door

**Owner:** Correct this one, please.

**Corrector:** This one is code, and not a proposal. There is another step for that.

*A pull request with code*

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
