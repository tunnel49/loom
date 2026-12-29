## Summary

We have a command that scores the project's pillars for one week. It prints the scores where it is run, and then they are gone. So are we
getting better? Nobody can say, and nobody can look it up on a phone. With this change the command can also send the scores to Grafana, which
keeps them side by side and draws the line. It sends only when it is asked to.
Now and then we will change how something is counted, and then a score jumps, although the week was like any other. How would you tell? Every
number of a metric carries a small mark that says which way of counting it came from. The day the mark changes is the day to be careful with.
So what could go wrong? Grafana could refuse. Nobody has tried this with our key yet. Then you still get the scores on the screen, together
with what Grafana said, and the command says that it failed. If you say yes, you say yes to the names that the numbers get in Grafana, since the
dashboard will be built on them, and to the new sentences that the tests are written in.

## Script

Setting: the last days of December, and a day some weeks later.

Actors: the owner, the command, GitHub, Grafana, and a narrator.

### Scene 1: The scores are sent

**Owner:** Score this week, and send it.

**Command:** The agent isn't done until the checks pass: two point nine. Hand over goals, not tasks: no score, since it has no metric yet.

**Narrator:** It prints that as it always did. Then it sends the same numbers to Grafana.

**Grafana:** I have the two point nine. For handing over goals I have nothing, and not a zero.

**Owner:** Good. A zero would have looked like a very bad week.

*The scores of a week are sent*, *What isn't measured has no score in Grafana*

### Scene 2: Grafana refuses

**Grafana:** This key has no right to write metrics.

**Command:** Here are your scores. Grafana didn't take them, and this is what it said. I failed.

**Owner:** Does it have to fail? I have the scores.

**Narrator:** Sending them was what you asked for. If the command said that all is well, the line in Grafana would just end, and nobody would
know why.

*Grafana refuses the key*

### Scene 3: A jump that isn't one

**Narrator:** Weeks later, one metric is counted by a stricter rule. Its score falls from four to two overnight.

**Owner:** What happened to us?

**Grafana:** Up to yesterday the numbers have the mark one. From today they have the mark two.

**Owner:** So it was us who changed the rule, and not the week.

*A metric is counted in a new way*

### Scene 4: Last week, too late

**Owner:** I forgot last week. Send that one too.

**Command:** No. Only the week that ends now can be sent. I haven't asked GitHub for anything.

**Narrator:** Grafana takes no old numbers after newer ones. The owner can still have last week printed.

*An earlier week can't be sent*

## Who talks to whom

```mermaid
sequenceDiagram
  participant P as pillars --send
  participant H as GitHub
  participant G as Grafana
  P->>H: the pull requests of the week that ends now
  H-->>P: answers, or a refusal: nothing is printed or sent
  P->>P: prints the scores
  P->>G: all numbers in one request
  G-->>P: taken, or a refusal: the command fails
```

## Choices

- **The mark is an attribute of each number, not a number of its own.** A line in Grafana then ends and a new one begins on the day of the change,
  whatever the dashboard does. As a separate number, someone would have to lay it beside the scores to see it. The price is that a question over
  several days around the change gives both lines.
- **A pillar's score has no mark.** Whoever sees it jump looks at its metrics, which have the pillar's name. A mark made from those of its metrics would
  be one more thing to explain.
- **The pillar's score is sent as printed, with one decimal,** so that Grafana and the output never differ.
- **How many metrics a score rests on isn't sent.** Grafana can count the metrics that have a score, since each is sent with its pillar's name.
- **An end is refused with `--send`, whichever it is.** Comparing it with now would need a rule for how close is close enough.
- **A missing setting is refused before the scores are worked out.** Whoever asks to send made a mistake that shows at once, and GitHub's requests
  are saved for later. Without `--send` the scores can still be had.
- **There is no second try.** A build tries for a minute, because a failure there is only a warning. Here the command fails visibly, and running it
  again costs nothing but the requests.
- **No new decision record.** Record 0039 is about the factory's runs, and stays right for them. That scores go as metrics follows from what
  Grafana can answer about traces, and is written in the proposal.

## What isn't known

Everything about Grafana's answers comes from documentation. If the real ones differ, the command is most likely to fail and to show the
answer, since it takes nothing but a clear yes as one.
