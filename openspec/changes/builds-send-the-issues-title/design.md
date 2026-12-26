## Summary

Our dashboard has a list of what the factory worked on, and for each thing it shows only a number. You would have to know the numbers
by heart, or open them one by one. With this change, the factory also sends the title of each task, so the list can say what the work was.
So what could go wrong? Someone may give a task a new title later. Then the list still shows the old one, the one it had when the
factory worked on it. And if the title can't be read one day, you see the number, as today, and the work goes on. If you say yes, the
factory starts to send titles, and the list shows them from the next build on.

## Script

Setting: the factory, late in the evening. A list of today's work hangs by the door.

Actors: Narrator; Clerk, who keeps the list; Person, who reads it on the way out.

### Scene 1: What was that one?

**Person:** Forty minutes on this one. What was it?

**Clerk:** Yesterday I could only have told you its number. Today it says so: tally counts words too.

*A build of an issue with a title*

### Scene 2: No title tonight

**Clerk:** I can't get at the title of this one.

**Person:** Then what do you write?

**Clerk:** The number, and I leave the title empty. I don't make one up.

**Narrator:** The work goes on. On the page of the build stands one line that says why.

*GitHub doesn't give the title*

## Why the flow sends it

The dashboard only has what the flows send, and Grafana's source for GitHub can't be joined with that. The name of the OpenSpec change is
already in the flow's reach, but it is written for files, not for people, and not every flow has one.

## What stays

Spans that were sent before have no title. Grafana keeps them for 14 days, and the list shows their number alone.
