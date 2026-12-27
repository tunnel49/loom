## Summary

We want the factory to turn an idea into issues that it can work on. Today a person writes every one of those issues by hand.
With this change, you start the factory on an idea or on a Story. It finds what is settled there, and files it as new issues.
Each one says what is wanted and why, where it came from, and what it has to wait for. What happens to the rest? The factory
leaves it, and tells you what is missing. You can start it again later, and it won't file the same thing twice. So what could go
wrong? It could take something for settled that isn't, and nobody reads the issues before they are public. A wrong one has to
be closed by hand. So it files a limited number at once, and it doesn't build an issue that it filed until a person has edited
it. If you say yes, the factory's own account also gets the right to write issues, which it doesn't have today.

## Script

Setting: a Story about a small tool that counts words.

Actors: Narrator; Owner; Refine, the factory's new step; Finalize, the job that files the issues.

### Scene 1: A Story becomes issues

**Owner:** The Story says that the tool counts words, and that it remembers the counts. Where it keeps them isn't chosen yet.

**Refine:** I hand back one decision, where the counts are kept, and two Tasks. Counting can start now. Remembering waits for
the decision.

**Finalize:** I file all three under the Story, and mark the second Task as blocked by the decision.

*A Story becomes a decision and a Task, A Task that rests on a decision*

### Scene 2: Something isn't settled

**Narrator:** The Story also says that the tool could count letters, and not what for.

**Refine:** I file nothing for that, and report what is missing.

**Narrator:** The owner adds what it is for, and starts the step again. This time it files the letters, and leaves out the three
that are there.

*Some of it is filed, What was filed before*

### Scene 3: A filed Task is started

**Narrator:** The owner asks for a design of the first Task. The factory refuses, since no person has edited the Task yet.

**Owner:** I read it, correct a sentence, and ask again.

*An issue someone else wrote, in the spec that is there today*

## Who hands what to whom

```mermaid
sequenceDiagram
  participant I as loom's issues
  participant P as prepare
  participant A as act, with the agent
  participant F as finalize
  I->>P: the idea or Story, and what is filed from it
  P->>A: what the agent is told, encrypted
  A->>F: stories, decisions, tasks and what was left, encrypted
  F->>F: checks all of them
  I->>F: what is filed by now
  F->>I: each issue with its links, a blocker before what it blocks
```

## Choices

- **The App of finalize files the issues, not the job's own token.** The job's token would need the right to write issues for the
  whole job, for every step and before the check. The App's token is made after the check, for this result alone. It also
  counts as an event, so a new issue is on the board at once. The price is that the App may then write issues wherever it is
  installed, though only a job in finalize's own file can be that App. The change that answers discussions chose the job's token,
  because there a flow writes and not finalize.
- **What is filed already is found by the links, not by a hidden mark.** Every filed issue links the one it came from, and so do
  many that people filed by hand. A mark would miss those. The price: an issue that only mentions the idea and has the
  same title counts as filed. The run page names it.
- **The agent and the code both look for what is there.** The agent sees that a part is covered under another title. The code
  sees what was filed since, and doesn't depend on the agent.
- **Three lists instead of one with types.** A task needs a change and a story mustn't have one. With a list for each, the
  form says so, and the agent is told while it can still put it right.
- **A run that GitHub interrupts isn't rolled back.** Closing what was filed would leave more to clean up than going on from there.
- **The rule on who wrote an issue stays.** To let the factory work on what it filed would be a change to who is trusted, which
  a decision record settles today. It is a choice of its own, once we know how often people edit nothing but a word.

## The cases the instructions were written to

None has been run: that takes the real model.

| Situation | What the agent has to do |
|---|---|
| An idea with one clear part and many vague ones | One Story, and the rest in what it left |
| A Story that says all about two changes, one of which needs the other | Two Tasks, the second blocked by the first |
| A Story whose change rests on a choice that nobody has made | A decision, and the Task blocked by it |
| The same, but a decision record settles the choice | The Task alone, with what follows from the record in its text |
| A Story with a part that would take several changes and isn't thought through | A Story for that part |
| A limit that the Story mentions once, for a single Task | The limit is in that Task's text |
| A part that an issue with another title covers, or a closed one | Not hand it back |
| A part that belongs in another repository | Leave it, and say so |
| Nothing is settled | No issue, and what is missing |
