## Summary

When an agent has worked for us, the factory keeps its whole trail on the issue. But only at home. When the agent worked in another of our
repositories, the door there is shut, the factory leaves a warning, and after a while the trail is gone. So everything we learn, we learn from
one place. With this change, the factory gets a pass for the other doors. It fetches a new one each time, just before it needs it, because a
pass soon runs out and the work often takes longer. Each pass opens one repository, and only its issues. So what could go wrong? GitHub could
refuse the pass. Then we get the same kind of warning as today, and the work goes on. And somebody could steal one? It is never written down
where others can read it, and it is soon worthless. If you say yes, you say yes to this: the program that runs our factory can write to the
issues in all our repositories, and what the agents did there stays public on them.

## Script

Setting: the factory, and the houses around it. Every issue has a folder in its own house.

Actors: Narrator; Clerk, who looks after the folders; Porter, who gives out passes; Person, who wants to know what happened.

### Scene 1: The house next door

**Narrator:** An agent has worked next door for a long time. Now it is done, and the clerk has its notes.

**Clerk:** I need a pass for the house next door.

**Porter:** Why didn't you fetch it this morning, when the work began?

**Clerk:** Because it would have run out by now. I come when I have something to put away.

**Porter:** Here you are. It opens that house and no other, and there only the folders.

**Narrator:** The clerk puts the notes in the folder. When the next agent is done, the clerk comes for another pass.

*An issue in dialekt, A build that outlasts a token*

### Scene 2: At home

**Person:** Do you need a pass for our own folders too?

**Clerk:** No. For those I have my own key, as always.

*An issue in loom*

### Scene 3: No pass

**Porter:** Nobody has told me about you in that house. No pass.

**Person:** So does all the work stop?

**Clerk:** No. I leave a note on today's page: these notes weren't kept, I got no pass, and this is what the porter said.

**Narrator:** The notes are still in the old log for a while. Whoever reads the warning in time can get them there, and have the clerk let in.

*The App isn't installed*

### Scene 4: A long queue

**Porter:** Too many people. Come back in a minute.

**Narrator:** The clerk waits the full minute, and asks again from the start.

**Porter:** Now it's your turn.

**Person:** May I see that pass?

**Clerk:** No. Nobody sees it, and it isn't in any of my notes.

*GitHub throttles the sign-in, Nobody can read the tokens*

## Order of events

For an issue in another repository than loom:

```mermaid
sequenceDiagram
  participant F as Flow
  participant I as GitHub's identity service
  participant G as GitHub's API
  F->>G: read the run's log, with the job's token
  G-->>F: the session
  F->>I: who is this job?
  I-->>F: identity token
  F->>G: where is the App installed?
  F->>G: a token for this repository's issues
  alt GitHub trusts the job
    G-->>F: the App's token
    F->>G: save the session, with the App's token
  else GitHub refuses
    G-->>F: its message
    F->>F: warning on the run page
  end
  F->>F: go on as the Step's end says
```

## Choices

1. **Without a client ID, the job's own token is tried, as today.** GitHub's refusal is then the warning, word for word as it is now. Not asking
   GitHub at all would need a message of our own.
2. **After a refused sign-in, the job's own token isn't tried.** It can't write there, and its refusal would hide the reason.
3. **The warning says that it was the sign-in.** GitHub's "Not Found" alone would read as if the issue were missing.
4. **A new token for each session, never one that is kept.** Keeping one would save a few calls, and the Flow would have to watch its age.
5. **The sign-in is part of the Activity that saves.** As an Activity of its own, it would hand the token through Temporal, which keeps what
   passes through it.

## Risks

- The three calls were read in the source of GitHub's own action, and nobody has made them from Go. Tests with a stand-in can't show that GitHub
  takes them. → The first Flow in another repository shows it, and a refusal is a warning with GitHub's message.
- Signing in without a private key is in public preview at GitHub. → If it changes, sessions elsewhere are warnings again, and no Flow fails.
