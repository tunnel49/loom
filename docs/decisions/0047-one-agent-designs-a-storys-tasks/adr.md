# The agent that splits a Story also writes its Tasks' designs

**Decided:** one agent splits a Story into Tasks and writes each Task's design, in the same run. Finding the Tasks already takes
design choices, so a second agent would make them again, knowing less.

**For your Change**
- A Task that comes from a Story doesn't go through the Step `propose`. Other Tasks still do.
- This is only about who writes a Task's design. Proposals, decision records and the Story settle parts of it too, and the agent
  is given those.
- Where a Task rests on a decision that nobody has made, the agent asks for the decision and names the Tasks that depend on it.
  Those get their designs once it is made, and the others don't wait.
- Where a Task's Change is kept, and how it is approved, stays as in
  [weave/ADR-0035](https://github.com/tunnel49/weave/blob/main/docs/decisions/0035-an-approved-task-is-signed/adr.md).

**Turned down**
- Giving `propose` the Story and the other Tasks: it would know enough, but still make the same choices again.
- The same agent, but one Task at a time, when its turn comes: nobody sees early that two Tasks don't fit together.

**The strongest case against:** a Story with many Tasks makes one long run, and a change of direction wastes more designs.

**Look again when** such a run reaches its limit of turns, or designs often have to be corrected before they are built.

**Evidence:** 2026-12-31, [22 designs counted](evidence.md). Not tried yet: today `split` and `propose` are still two Steps.
