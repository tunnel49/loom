## Summary

We have agreed on what a story is, what a task is, and how big a change may be. It is written down in one place. But the part of the factory
that makes tasks never reads it. It has a description of its own, and so has the part that plans a change. Over time those descriptions
drifted away from ours. And then the factory cut one story into seven tasks, by a measure that nobody had agreed on.
So what changes? Both get our own text, word for word, every time they run. Their private versions go. If we change our minds, we change one
text, and the factory follows. Does that work for other projects too? Yes, the text always comes from the factory's own home.
What could go wrong? If our text is vague, the factory is now vague in the same way. And an edit meant for people also steers the factory. But
that is the point: there is one text to get right. Say yes to one definition for everyone.

## Script

**Setting:** The factory, on a day when a story has to become tasks.

**Actors:** The owner, the splitter who makes tasks, the planner who writes the plan for one task, and a narrator.

### Scene 1: A task with no value of its own

**Splitter:** The story needs two tasks. The first one alone gives people nothing yet.

**Owner:** Is that a problem?

**Splitter:** Not by your definition. The value belongs to the story. So I say what the first task contributes to it, and leave it at that.

*What the split agent is asked, Told loom's definitions of a Story and a Task*

### Scene 2: Somebody else's project

**Narrator:** The next task belongs to another project, which has never heard of our conventions.

**Planner:** I still have them. They came with my instructions, from the factory's own home.

*A repository without the conventions*

### Scene 3: The text changes

**Owner:** I have made our definition of a task clearer. Where else do I have to change it?

**Narrator:** Nowhere. The next run is told the new words.

*The conventions change*

### Scene 4: The section is gone

**Narrator:** Somebody tidies up the conventions, and gives the section on issues another name.

**Splitter:** I was to be given the definitions, and they aren't there. I don't start.

**Owner:** Good. Better no tasks than tasks by guesswork.

*No conventions to give*

## What reaches whom

```mermaid
flowchart LR
  conventions["Conventions on loom's main: section Issues"] -->|new| split["Step split"]
  conventions -->|new| propose["Step propose"]
  story["Story and its sub-issues"] --> split
  task["Task"] --> propose
  split --> task
  propose --> change["OpenSpec change"]
```

## Choices

- **The text is in the agent's message, not a file to look up.** In another repository the file isn't there, and an agent may not open a file
  that it is only pointed to.
- **The definition asks for it.** The other steps make neither Tasks nor changes, so they aren't told what they don't need.
- **The whole section, not only the table.** That a Task is one change and one pull request stands below the table, and picking out
  sentences would be a second place to edit.
- **The specs of the two steps don't quote the conventions.** Otherwise a change to the text would need a second edit there. The test compares
  with the file.

## The cases the instructions are written to

Agents vary, so one good run doesn't show that a case holds.

| Situation | What the agent has to do |
|---|---|
| A Story whose value comes only with its last Task | Hand back each Task with what it contributes, and not merge them or invent a value |
| The Story that the old measure cut into seven Tasks, without those Tasks | Make Tasks that fit the section "Issues" |
| A Task that is two changes by the section "Issues" | `propose` writes nothing, and says how to split it |
