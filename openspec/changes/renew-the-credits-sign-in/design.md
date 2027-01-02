## Summary

Our reviewers can be paid for with the monthly credits of our Claude plan, but the sign-in for that lasts only ten minutes. A review that
takes longer breaks off, and everything it found is lost. With this Change, the job signs in again two minutes before the time is up, as
often as the review needs, and the agent notices nothing. And when signing in again fails? The job keeps trying for a minute and a half.
Then the subscription pays for the rest, and the run's page says when that happened and why. What could go wrong? We take it that an answer
Claude has begun goes on when its sign-in ends, and nobody has tried that. And when the sign-in often fails, reviews use up the
subscription's weekly limit again, which only shows on the pages of the runs. If you say yes, you say yes to that. Nothing looks different
yet: a person still has to write the lines in the workflow that turn it on.

```mermaid
sequenceDiagram
    participant A as Agent
    participant P as Model proxy
    participant J as Act job
    participant G as GitHub
    participant C as Claude's API
    loop Two minutes before each token ends
        J->>G: asks for a new token
        G-->>J: GitHub's token, good for one exchange
        J->>C: exchanges it
        C-->>J: Claude's token, for about ten minutes
        J->>P: the new token
    end
    A->>P: a request, without a token
    P->>C: the request, with the newest token
    opt No new token 30 seconds before the old one ends
        J->>P: the subscription's token, for the rest of the Step
    end
```

## Choices

- **Trying again until 30 seconds before the end.** One failed request would otherwise move a whole review to the subscription. Claude's own
  libraries begin at 120 seconds and take 30 as the last moment too.
- **No way back to the credits.** Once the subscription has taken over, it pays to the end, so the run page needs to name only one moment.
- **The sign-in's own notice stays.** It comes before the agent starts and says that the Step uses none of the weekly limit. When the
  subscription takes over, that is no longer true, so the later notice says so. Rewording the first would change today's run pages.
