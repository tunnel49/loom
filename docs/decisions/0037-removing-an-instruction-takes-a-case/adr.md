# An instruction is removed only when a case shows it isn't needed

**Decided:** passing our cases without a line doesn't show that the line is unneeded. The cases also have to be
able to notice that it is gone.

**For your change**
- To remove a line as unneeded, run a behaviour case for it
  ([0032](../0032-instructions-are-tested-on-cases/adr.md)) with and without the line, on the model that uses it.
  It may go if the case passes both ways.
- The case counts once it has passed an answer that keeps to the line and failed one that breaks it.
- No such case? Write one, or leave the line.
- A line needs no case when it is out of date, when its reader is told the same elsewhere, or when a check enforces it.
- Shorter wins only between texts that hold the same rules.

**Turned down**
- Asking only the reviewer whether a case is missing: they see the same passed cases.
- Trimming freely and restoring what breaks. The strongest case against us: rules are followed less the more
  there are, and a case per line makes trimming slow. But a lost rule leaves no trace.

**Look again when** cases cost more than the lines they let us remove, or a removed line has to come back.

**Evidence:** 2026-12-25, [one study](../../sources.md#instructions-tested-on-cases-adr-0037), on one model. We haven't
tried it ourselves.
