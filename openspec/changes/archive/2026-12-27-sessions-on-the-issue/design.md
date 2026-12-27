## Summary

When an agent works for us, it leaves a trail: every command, every answer, every change. Today that trail is only in a log, and
after a while the log is thrown away. So when something goes wrong, somebody has to be quick, and has to know where to look. With
this change, the factory puts the whole trail on the issue that the agent worked on, each time, as soon as the agent is done. Also
when it failed? Above all then, because those are the ones we want to understand. So what could go wrong? The issue could refuse
it. Then there is a warning, and the work goes on as if nothing had happened. The factory may also stand still for some minutes
while it keeps trying. And there is one thing to know before you say yes. The trail is public today, but it fades. On the issue it
stays until somebody takes it away. If you say yes, you say yes to keeping it.

## Script

Setting: the factory, at the end of a working day. Every issue has a folder.

Actors: Narrator; Builder, an agent that writes code; Clerk, who looks after the folders; Person, who wants to know what happened.

### Scene 1: The one that gave up

**Builder:** I have run out of turns. I'm not finished.

**Clerk:** Then I take your notes as they are.

**Person:** Why keep the notes of something that failed?

**Clerk:** Because you will ask me what the time went to. Last time you had to dig for it yourself.

**Narrator:** The clerk writes on the cover who it was and which run it was, and puts the notes in the folder of the issue.

*A step that fails*

### Scene 2: Too thick for one envelope

**Clerk:** This one wrote a lot. It doesn't fit.

**Person:** Then leave out the boring pages.

**Clerk:** I leave out nothing. I use two envelopes, and write on them: one of two, two of two.

**Narrator:** Halfway through, the clerk is called away. A colleague takes over, looks into the folder, sees the first envelope, and adds
only the second.

*A session larger than one part, The job is lost between two parts*

### Scene 3: A folder that stays shut

**Clerk:** This issue belongs to the house next door. They won't let me at their folders.

**Builder:** Does that mean my work doesn't count?

**Clerk:** Your work counts. I only leave a note on today's page: these notes weren't kept, and this is what the neighbours said.

**Narrator:** The notes are still in the old log for a while. Whoever reads the warning in time can get them there.

*An issue in another repository*

### Scene 4: Nothing to keep

**Person:** There is no envelope for this run.

**Clerk:** The door was locked in the morning. The builder never got in, so there is nothing to keep, and nothing to warn about.

*The job `act` never ran*

## Order of events

```mermaid
sequenceDiagram
  participant F as Flow
  participant G as GitHub
  F->>G: start the step's run
  G-->>F: the run has ended, however it did
  F->>G: read the log of the job act
  alt the log has a session
    F->>G: save it on the issue, in as many parts as it takes
    G-->>F: saved, or refused: a warning
  else the agent never started
    Note over F: nothing to save
  end
  F->>F: go on as the step's end says
```

## Choices

1. **The flow waits for the saving.** Doing it beside the next step would save a few seconds, and a flow could then end with a
   session still on its way.
2. **A fixed size for a part, not the largest that GitHub takes.** GitHub documents no limit. The size chosen is the one that
   was tried and came back unchanged.
3. **A cut can fall inside a line.** Cutting only at line ends would make each part readable alone, but a single line can be
   longer than a part.
4. **The times in front of the log's lines are left out.** With them no line would be JSON. When each line was written is
   lost with the log.
5. **No list of repositories.** GitHub refuses what the token can't do, and its message is the warning. Once the token can write
   elsewhere, nothing here has to change.

## Risks

- What GitHub takes was tried with filler text. A real session has many quotation marks and backslashes, and so makes a larger
  request. → If GitHub refuses it, the warning shows it with the first long session.
- Many sessions on one issue make its list of artifacts heavy. → The flow lists them only when it tries again.
