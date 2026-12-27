## Summary

You ask the factory for a design, and nothing comes. Is it still working? Did it ever start? Today you can't tell, although the
agent may have said exactly what is missing, in a place where nobody looks. With this change, it says so where you asked: in a
comment on the issue, in its own words, with your name on it. You can answer right there. And if something simply broke? Then
the comment says that, and leads you to the run. So what could go wrong? The agent's text could try to call other people, or
point at other work. That is why it is shown as plain text, and the only name that rings a bell is yours. The factory could
also stumble while it writes, so it looks whether its comment is already there before it tries again. If you say yes, you say
yes to one comment for each try that came to nothing, and to the agent's reason standing in the open.

## Script

**Setting:** A piece of work that waits for its design, on a late evening.

**Actors:** Mona, who asks; the designer, an agent in a closed workshop; the flow, which carries things between the two; and a
narrator.

### Scene 1: There is a reason

**Mona:** Please design this.

**Designer:** I can't. These are two pieces of work, and I would split them here.

**Narrator:** Until now, that stayed in the workshop's log.

**Flow:** Mona, there is no design, and this is what the designer says.

**Mona:** Fair enough. The first half is what I need now.

*The agent says why, Started for someone*

### Scene 2: The designer falls over

**Narrator:** This time the designer breaks off halfway, without a word.

**Flow:** Mona, there is no design. I have no reason to give you, because the work broke down. Here is where you can see how far
it got.

**Mona:** Then I just ask again.

*The step breaks down*

### Scene 3: A name too many

**Designer:** I can't do this. Mallory should decide, and that other issue can be closed.

**Flow:** I pass on your words, but only as words. Nobody but Mona is called, and nothing gets closed.

*A reason that tries to act*

### Scene 4: The messenger is replaced

**Narrator:** The flow has just put up its comment when the machine that it runs on is lost.

**Flow:** I'm back, on another machine. Did I write to Mona already? Yes, there it is. Then I'm done.

*Another job goes on with the flow*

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

## Risks

- The step can fail after it has opened its pull request, when it can't hand on which one it is. The comment then says that
  there is no design, as the run page does today. → Accepted. It is rare, and the pull request is there to see.
- An answer below the comment doesn't start a new design by itself. → Whoever wants one sets the label again or uses the form.
