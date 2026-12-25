## Summary

When the factory builds something, the story is scattered. A bit of it is in the issue, a bit in the runs, a bit in the pull
request. Nobody sees the whole. With this change, the factory tells the story as it happens. Each time a step ends, it sends
Grafana a short note: this is what ran, this is how long it took, and here is the link. Everything about one issue ends up in
one picture. Why send it right away, and not once a day? Because we tried, and notes that came hours late were mostly not
found. So what could go wrong? Grafana could be down. Then there is a gap in the picture and a warning on the page, and the
build goes on as if nothing had happened. The notes are gone after fourteen days, and that is fine for now. If you say yes, you
get the notes. The pictures come after that.

## Script

Setting: the factory, on an ordinary day. On the wall hangs a board where anyone can follow the work.

Actors: Narrator; Builder, who writes the code; Reviewer; Clerk, who keeps the board; Person, who wonders how it is going.

### Scene 1: The board fills up

**Builder:** Done. The pull request is open.

**Clerk:** Noted: twenty minutes, and here is the link.

**Person:** It isn't finished, is it?

**Clerk:** No. The review is still running, but you can already see how far it has come.

**Reviewer:** One thing must be fixed, and two should be.

**Clerk:** Noted. And that was the whole build.

*A build with a review; While the build still runs*

### Scene 2: The second try

**Builder:** I couldn't do it. My change came out empty.

**Narrator:** The clerk marks it in red. An hour later the builder tries again, and this time it works.

**Person:** Where do I find the first try?

**Clerk:** Right beside the second. It is the same issue, so it is the same picture.

*A step that failed; A second build of the same issue*

### Scene 3: Nobody at the board

**Clerk:** They won't let me in. They say my key is wrong.

**Builder:** And what do I do?

**Narrator:** Nothing. The builder goes on, and the pull request opens as always. On the page of the build stands one line that says the key was refused. So a person knows, and no work was lost.

*Grafana refuses the key*

## Order of events

```mermaid
sequenceDiagram
  participant F as Flow
  participant G as GitHub
  participant C as Grafana Cloud
  F->>G: start implement
  G-->>F: ended, pull request 42 is open
  F->>C: implement, PR 42 opened
  F->>G: start review
  G-->>F: ended, its findings
  F->>C: review
  F->>C: the build itself
```

## What was tried

On 2026-12-25, with Grafana 13.4.1 and its trace store Tempo on a local machine, not on Grafana Cloud:

- One issue's spans were sent in five parts, each as it ended, and a step before the build it belongs to. The trace showed both builds, each
  with its steps under it.
- The search listed those builds, and the review with its two numbers, within 25 seconds.
- Spans that had ended 8 minutes or more before they were sent weren't listed by the search after a minute. Looked up by the trace's ID, they were there.
