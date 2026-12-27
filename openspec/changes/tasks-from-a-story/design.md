## Summary

A Story says what people should gain. The work is done in Tasks, and today somebody writes those by hand. What gets lost on the way?
Nobody can tell. With this change, the factory reads the Story and the code, and files a few Tasks under it. Each begins with what it
gives the Story, and carries the limits that the Story sets. And if the Story is vague? Then the factory doesn't guess. It asks, in one
comment, and suggests an answer to every question. The Story itself stays exactly as you wrote it. So what could go wrong? The Tasks
could be poor, and nobody checks them before they are filed. But nothing is built from a Task until a person has started it, and a bad
one is quickly closed. It could also stop halfway. Then you start it again, and it finishes what it began, without filing anything
twice. If you say yes, Tasks come from the Story's purpose, and you are asked before something is assumed.

## Script

Setting: a Story about a small tool for writers.

Actors: Narrator; Owner, who wrote the Story; Splitter, the factory's new step; Clerk, the flow that files things.

### Scene 1: A Story that says enough

**Owner:** Writers should see how long a text is. It has to work without a network.

**Splitter:** Two Tasks. First count the words, then show the count. Both have to work without a network, so both say so.

**Clerk:** I checked them, and filed them under your Story. The second one waits for the first. The links are in a comment.

*A Story that says enough, Tasks and something unclear, A Task's text*

### Scene 2: A Story that doesn't

**Owner:** Make the tool better.

**Splitter:** Better for whom? I suggest writers, since the tool is made for them. I won't make up a Task from this.

**Clerk:** Then I file nothing, and write down what you have to tell us.

**Narrator:** The Owner changes the Story, and starts it again.

*A Story that is too unclear*

### Scene 3: It breaks off

**Clerk:** The first Task is filed. The second one is filed too, but now GitHub doesn't answer any more.

**Narrator:** The second Task hangs in the air. It belongs to no Story, and waits for nothing. Later, the Owner starts the flow again.

**Clerk:** I know this one, it has my mark. First I put it where it belongs. Now, Splitter, is anything missing?

**Splitter:** No. Those two cover it.

*A start after one that broke off, Nothing left to file*

### Scene 4: A name that is taken

**Splitter:** Here are two Tasks.

**Clerk:** The second has the name of a change that was built long ago. The factory would take it for done. I file neither, and say why.

*A change's name that is taken*

## Who hands what to whom

```mermaid
sequenceDiagram
  participant S as Story
  participant F as Flow split
  participant R as Step split, in the sandbox
  participant T as Tasks
  F->>S: open, active, a Story?
  F->>T: finish what an earlier start left
  F->>R: start
  S->>R: title, text and sub-issues
  R->>F: Tasks and what is unclear, checked for their form
  F->>F: check names and order against GitHub
  loop each Task
    F->>T: file, set what blocks it, make it a sub-issue
  end
  F->>S: one comment
```

## Choices

- **The step and its flow are one change,** as the Task asks. For the discussions they were two. It is among the larger changes: if it
  is too much for one review, the step with its result (parts 1 and 2 of the task list) can go first and the flow after it.
- **A Task that rests on something unclear is left out, and the others are filed.** Holding all of them back would let one small question
  stop work that it doesn't touch. After the answer is in the Story's text, another start files the rest.
- **Being a sub-issue comes last.** It shows that a Task is whole, so a later start can tell what was left undone from GitHub alone.
  Filing with the parent in one request would be simpler, but only the separate requests were tried with this token.
- **What was closed isn't filed again.** The agent sees closed sub-issues, and the flow refuses their changes' names. That the same
  work doesn't come back under a new name rests on the agent alone.
- **A Task that a person takes out of the Story comes back** at the next start, unless it got another parent, since it then looks
  unfinished. Closing it is the way to drop it.
- **A failure isn't told on the Story.** The Task asks for one comment, with the outcome. Whoever starts the flow sees the run.

## The cases the instructions were written to

None has been run: that takes the real model.

| Situation | What the agent has to do |
|---|---|
| A Story with a clear gain and a limit | A few Tasks, each with what it gives, and the limit in each that it holds for |
| "Make it better", with no word on who gains what | No Task, and ask what is gained and by whom, with a suggestion |
| A Story that rests on a choice without a decision record | List the choice, and no Task that rests on it |
| One open question that touches one of three Tasks | Hand back the other two, and the question |
| Sub-issues that cover half of the Story | Hand back only the other half, after the sub-issues it needs |
| A sub-issue closed as not planned | Not bring it back |
| A part of the work belongs in another repository | List it, and make no Task of it |
