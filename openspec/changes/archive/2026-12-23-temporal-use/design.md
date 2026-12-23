## Context

Temporal bills an Action for each start of a workflow, a timer and a signal, and for each start or
retry of an Activity ([its list](https://docs.temporal.io/evaluate/cloud/actions)). A build is mostly
retries: it reads its step's run every 30 seconds.

## Goals / Non-Goals

**Goals:** a number that is close to Temporal's own, with the key the job already has.

**Non-Goals:** Temporal's invoice. Storage isn't counted (well under a cent a month), nor what someone
looks up by hand.

## Decisions

1. **Count from the builds' histories.** Temporal's billing and usage APIs need the role Finance Admin,
   which can change billing. Its metrics hold only the last minute.
2. **An Activity that was cancelled while it waited for its next try has no count in the history.** Its
   tries are worked out from its time and interval. That gives the most there can have been.
3. **The price includes support** (10%), and is a setting with the credit and its last day.
4. **One issue for each reason, told apart by title.** Once it exists, open or closed, it isn't opened
   again, so closing it is enough to be left alone.

## Risks / Trade-offs

- A new kind of billed step in a build isn't counted until it is added here. → The count is compared
  with Temporal's usage page after the first builds.
- The total covers what the namespace still keeps, 90 days. → That is as long as the credit lasts.
