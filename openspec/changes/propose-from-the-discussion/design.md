## Summary

You talk with the factory about a piece of work, and at some point the two of you agree. What happens then? Today, nothing.
The one that writes the plan never hears what was said. It reads the first description, and nothing below it. With this
change it reads the whole conversation, and writes down what you agreed on. And if you changed your mind halfway? Then your
latest word counts. The factory talks along in that conversation, so couldn't it take its own ideas for yours? It is told
that its own words are a suggestion, until a person agrees. Is something important still open? Then it writes nothing, and
says what you have to decide. So what could go wrong? It could read a passing remark as a decision. But the plan comes to you
before anything is built, so you see it there. Say yes to a plan that has listened.

## Script

**Setting:** A piece of work whose description is a few weeks old, with a conversation below it.

**Actors:** The person who wants the work done, the answerer who speaks for the factory, the planner who writes the plan, and a
narrator.

### Scene 1: A change of mind

**Narrator:** The description says that a missing file is skipped.

**Answerer:** I suggest that we stop, and name the file.

**Person:** Yes, better. Do that.

**Planner:** The description says skip, but the person said stop, and said it last. So the plan says stop. I also mention that
the two differed.

*A Task whose change is to be written, Told to follow the discussion*

### Scene 2: Nobody has answered

**Answerer:** Should two files be counted together, or each by itself?

**Narrator:** Below that, there is nothing.

**Planner:** I can't plan this without knowing. A suggestion isn't a yes. I write nothing, and say what has to be decided.

*Told to leave open questions to a person*

## What reaches whom

```mermaid
flowchart LR
  text["Task: title and text"] --> propose["Step propose"]
  talk["Task: discussion"] -->|new| propose
  propose --> change["OpenSpec change, approved by a person"]
  change --> implement["Step implement"]
  talk --> history["Reviewer with the history"]
  change --> history
```

## Choices

- **The step reads the discussion, and nobody edits the Task's text.** The factory can't do that: the next step refuses a text
  that nobody with Write was the last to write. And a person shouldn't have to.
- **Only a question that the work can't go on without stops the step.** The factory's answers also list what is open and can
  wait. If that stopped the step, hardly any Task would get its change.
- **It holds wherever a proposal is kept.** Whether an approved change is on `main` or on its Task's issue, the step that writes
  it needs the discussion in the same way.
