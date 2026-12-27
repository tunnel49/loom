## Summary

Our issues have types, such as Story and Task, and fields, such as Capture kind. Until today a workflow in loom decided
both. Now Tackler does, because there we see what will change before it happens. But the old workflow is still there, with
its old list. Run it once more, and it would switch on a type that we have just retired. So this change takes that part out
of the workflow. What is left? It still puts our issues on the board, and that works as before. What could go wrong? Very
little, since code only goes away. If you say yes, one place decides, and nothing undoes it.

## Script

Setting: the evening Tackler took over the types and fields.

Actors: the owner, the planning workflow, and a narrator.

### Scene 1: A run after the move

**Narrator:** Tackler has turned the type Goal off, and has made a field for size.

**Planning workflow:** I put two missing issues on the board. I didn't look at types or fields.

**Owner:** And Goal is still off. Good.

*Types and fields that loom doesn't know, intake adds the issue between the plan and the approval*

### Scene 2: The board appears in between

**Narrator:** There is no board yet, so the plan is to make one. Before it is approved, somebody makes it.

**Planning workflow:** This is no longer what you approved. I stop, and change nothing.

*The project was made after the plan*
