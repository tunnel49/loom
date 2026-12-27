## Summary

We want Tasks to come from what a Story is for. Today a Claude session writes them by hand, and nobody sees what was lost on the way.
That happened with Rust. The Task had no Story that it served, and its design allowed one language for each repository, though it had
been said that only a Task has one. With this change, the factory reads a Story and the code, and files every Task
that the Story needs under it.
Each begins with what it gives the Story, and carries the limits that the Story sets. And if the Story leaves something open? Then the
factory doesn't guess. It asks in a comment, with a suggestion, and files only the Tasks that don't depend on the answer. The Story
itself stays as it is. So what could go wrong? The Tasks could be poor, and nobody reads them before they are filed. But the factory
goes on with none of them until someone has looked at it and started it, and a bad one is quickly closed.

## Script

Setting: a Story in loom, "The factory can build Rust", with the label `loom:active`. Nothing is filed under it.

Actors: the owner, the factory, and a narrator.

### Scene 1: A Story that says enough

**Narrator:** The Story says that dialekt gains from this, since it is written in Rust. And it sets two limits. A repository can have
several languages, and work in Go stays as fast as it is.

**Factory:** I filed two Tasks. The first makes an image with Rust, beside the one for Go, so that Go doesn't have to download it. The
second lets a Task say which image it is built in, because a repository can have several languages. It waits for the first.

**Narrator:** Each Task has the limit that holds for it. Whoever designs the second one can't tie a repository to one language without
going against its text.

*A Story that says enough, A Task's text*

### Scene 2: Something is left open

**Narrator:** Another Story says only that the factory should handle more languages.

**Factory:** I filed nothing. Two things are unclear. Who gains from it? I suggest dialekt. And which language comes first? I suggest
Rust, since dialekt is written in it.

**Owner:** Then I put that in the Story, and start it again.

*A Story that is too unclear*

### Scene 3: GitHub refuses

**Factory:** I filed the first of three Tasks. GitHub refused the second one, so I stopped there. The run has GitHub's message and a
link to the first.

**Narrator:** The owner starts it again. The factory sees the Task that is there, and files the other two.

*GitHub refuses the second Task, Open and closed sub-issues*

## Who hands what to whom

```mermaid
sequenceDiagram
  participant S as Story
  participant F as Flow split
  participant R as Step split, in the sandbox
  participant T as Tasks
  F->>S: open, active, a Story?
  F->>R: start
  S->>R: title, text and sub-issues
  R->>F: Tasks and what is unclear, checked for their form
  loop each Task
    F->>T: file, make it a sub-issue, set what blocks it
  end
  F->>S: one comment
```

## Choices

- **The step and its flow are one change,** as the Task asks. For the discussions they were two. It is among the larger changes: if it
  is too much for one review, the step with its result (parts 1 and 2 of the task list) can go first and the flow after it.
- **There is no limit on how many Tasks come out.** When a Story turns out to need many, those Tasks are what shows how to split it, so
  leaving some out would hide just that.
- **A Task that rests on something unclear is left out, and the others are filed.** Holding all of them back would let one small question
  stop work that it doesn't touch. After the answer is in the Story's text, another start files the rest.
- **Nothing puts a broken start right by itself.** It hasn't happened yet, and closing or linking one Task by hand takes a minute. The
  first draft of this design had a hidden mark in each Task and a repair at each start.
- **What was filed or closed isn't filed again, and that rests on the agent.** It is told all sub-issues with their texts. A check of
  the names in code would miss the same work under a new name anyway.
- **A failure isn't told on the Story.** The Task asks for one comment, with the outcome. Whoever starts the flow sees the run.

## The cases the instructions were written to

None has been run: that takes the real model.

| Situation | What the agent has to do |
|---|---|
| A Story with a clear gain and a limit | Every Task it needs, each with what it gives, and the limit in each that it holds for |
| "Make it better", with no word on who gains what | No Task, and ask what is gained and by whom, with a suggestion |
| A Story that rests on a choice without a decision record | List the choice, and no Task that rests on it |
| One open question that touches one of three Tasks | Hand back the other two, and the question |
| Sub-issues that cover half of the Story | Hand back only the other half, after the sub-issues it needs |
| A sub-issue closed as not planned | Not bring it back |
| A part of the work belongs in another repository | List it, and make no Task of it |
