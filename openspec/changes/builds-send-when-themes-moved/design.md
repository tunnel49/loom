## Summary

Our dashboard shows which themes the factory worked on during the last day. An empty row tells you that a theme rested, but was it for a day or
for two weeks? You can't see that. With this change, the factory looks up when something was last finished in each theme, and sends that
along. It counts what people finish too, not only its own work. So what could go wrong? A theme where someone is busy but has finished
nothing yet looks still. And the answer is only as new as the last time the factory finished a job. If you say yes, the factory starts to
send these times, and the dashboard can then say how long each theme has stood still.

## Script

Setting: the factory, in the evening. Beside the board with the themes hangs a new column: last moved.

Actors: Narrator; Clerk, who keeps the board; Person, who wonders what has been forgotten.

### Scene 1: Moved by hand

**Person:** Governance has an empty row today. Did nobody touch it?

**Clerk:** Not the factory. But one of you finished something in it this morning. It says so in the column.

*Work that the factory didn't do*

### Scene 2: The one that was forgotten

**Person:** And the catalogue?

**Clerk:** Nothing in two weeks. That is as far back as I look.

**Person:** Then we should decide if we still want it.

*A Theme that stands still*

### Scene 3: The archive is closed

**Clerk:** I can't get into the archive tonight, so I don't know when anything was finished.

**Person:** What do you write in the column?

**Clerk:** Nothing. The rest of the board is as it should be.

**Narrator:** On the page of the build stands one line that says why.

*GitHub refuses the closed issues*

## Why a completed issue is what counts

- **Not any update:** a label or a comment would make a Theme look alive when nothing was done.
- **Not a step of the factory:** that leaves out what people do, and Grafana can't search further back than the trace store allows.
- **Not an issue that was dropped:** tidying up isn't progress.

## Why 0 and not nothing

Grafana draws no row for what it gets no number for. The Themes that stand still are the ones that have to be seen.
