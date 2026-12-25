## Summary

The board is supposed to show what is being worked on. Today it can't, because every open issue sits in the backlog, even
when the work on it is nearly done. GitHub says it moves such issues by itself, but for ours it doesn't, and we don't know
why. So what changes? Our own helper, which already looks after the pull requests on the board, looks after the issues too.
While a pull request is open that will close an issue, the issue is in progress. If that pull request is dropped, the issue
goes back to the backlog. So what could go wrong? If you move an issue to in progress by hand, and nobody has opened a pull
request for it, the helper moves it back. And the helper needs a new right: it has to be allowed to change issues, where it
could only read them before. If you say yes, you say yes to that right too.

## Script

Setting: the board, on a day when the factory is building.

Actors: Narrator; Owner, who looks at the board; Helper, which keeps the board right; GitHub, which knows what closes what.

### Scene 1: Work starts

**Narrator:** The factory opens a pull request that will close an issue.

**Helper:** GitHub, does anything open close this issue?

**GitHub:** Yes, one pull request. It's still a draft.

**Helper:** Then the issue is in progress.

**Owner:** Now I can see what is being built, without opening anything.

*A pull request that closes an issue*

### Scene 2: The work is dropped

**Narrator:** The pull request turns out to be a bad idea, and somebody closes it.

**Owner:** The issue still says in progress.

**Helper:** I only look now and then. At my next round I ask again, and nothing closes it any more. Back to the backlog.

*The pull request was closed without a merge*

### Scene 3: The helper lacks the right

**Narrator:** Somebody merges this before the helper has its new right.

**Helper:** I moved the issue to in progress.

**GitHub:** You may not change that issue. I put it back.

**Narrator:** The board looks as it did before, and the helper tries again every round. That is why the right comes first.

## An issue's Status

```mermaid
stateDiagram-v2
  state "In progress" as progress
  state "In review" as review
  Backlog --> progress: an open pull request closes it
  Todo --> progress: an open pull request closes it
  progress --> Backlog: none does any more
  review --> progress: set by GitHub, a pull request closes it
  review --> Backlog: set by GitHub, none does
  progress --> Done: the pull request is merged
```

## Choices

- **The Status follows from the pull requests alone.** Intake keeps no note of what it moved. To spare an In progress that a
  person set, it would have to know who set it, and today nobody sets it by hand.
- **Back to Backlog, also for an issue that was Todo before.** Nothing remembers the earlier Status, and only a reopened
  issue gets Todo today.
- **Not waiting for GitHub's own moves.** They are a public preview, didn't work for us on 2026-12-25, and would put issues
  In review, which our board keeps for pull requests.
- **The Status on the project, and not the issue's own status.** Both need the same permission, and the project is what intake
  already writes to.
