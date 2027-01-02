## Summary

The factory has three reviewers, and each looks at every version of a pull request, from the first to the last fix. We want to try a fourth that
only looks at fixes, for 50 rounds. With this Change, a reviewer can be set up that way. It runs after a fix, beside the other three, and stops
by itself after its number of rounds. Nothing looks different yet, because no reviewer is set up like this.

The rounds are counted in a comment on an issue that we choose, with one line for each round. So anyone can see how far the trial is, and correct
it. The factory edits that comment after each fix.

If the comment can't be read or written, the new reviewer skips the round, and the page of the run says why. The other three carry on as always.
If two fixes end at the same moment in two projects, there may be a round too many. If somebody deletes the comment, the count starts again.

## The order of events

```mermaid
sequenceDiagram
  participant F as Flow fix
  participant I as Issue with the count
  participant N as Reviewer only after a fix
  participant R as The other reviewers
  Note over F: the fix is pushed
  par
    F->>R: starts their runs
  and
    F->>I: reads the count
    alt rounds are left
      F->>I: writes the round down
      F->>N: starts its run
    else none left, or the count can't be read or written
      Note over F: leaves it out
    end
  end
  Note over F: ends once all that were started have ended
```

## Choices

- **A comment, and not Temporal.** Temporal forgets a flow some time after it has ended, so a count of ended flows would shrink, and the
  reviewer would start again. A workflow that stays open only to count would work, but it would be hidden, and correcting it would take
  someone who knows Temporal.
- **Not GitHub's list of runs.** It wouldn't need to write anything. But it doesn't tell a second run after Claude's limit from a new
  round, a search in it gives at most 1,000 runs, and a list that is cut short would count too few and never stop the reviewer.
- **Not Grafana.** It forgets after 14 days, and nothing may depend on it.
- **The definition names the issue.** The factory could make an issue for the count by itself, but then it would have to find it again
  each time. The trial has an issue already.
- **One comment that is edited, and not one for each round.** An edit notifies nobody. The price is that of two edits at the same moment
  one can be lost, which is one round too many.
