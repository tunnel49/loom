## Summary

An idea can grow into dozens of issues, and today somebody types every one of them. With this change, the factory does the
typing. You start it on an idea or on a story, it finds what is settled there, and it files that. Each new issue says where it
came from, what it waits for, and everything that was said about it. And what about the rest? It stays where it is, and the
factory tells you what it left and why. You talk about it some more, and start it again. Won't it then file everything twice?
No. It is shown what is there already, and our own code checks once more. So what could go wrong? It could take something for
settled that isn't. Nobody reads the issues before they are public, so a wrong one has to be closed by hand. That is why it can
only file a limited number at once. And the factory won't work on an issue it filed until a person has edited it. If you say
yes, you also let the factory's own account write issues, which it can't do today.

## Script

Setting: a small tool that counts words, and a story about what it should do next.

Actors: Narrator; Person, who owns the story; Refiner, the factory's new step; Clerk, our own code that files things.

### Scene 1: A story becomes work

**Person:** It should count words, and it should remember the counts. Where it keeps them, we still have to choose.

**Refiner:** Then I have one decision, where the counts are kept, and two tasks. Counting can start now. Remembering waits for the decision.

**Clerk:** The decision goes first, then the tasks. All three hang under your story, and the one that has to wait is marked as blocked.

*A Story becomes a decision and a Task, A Task that rests on a decision*

### Scene 2: Something isn't settled

**Person:** Maybe it should count letters too. I don't know what for.

**Refiner:** Then I leave that with you. I file nothing for it, and I say what is missing.

**Narrator:** The story stays open. A week later the person writes down what for, and starts the step again.

**Refiner:** I see the decision and the two tasks. They are there, so I only add the letters.

*Some of it is filed, What was filed before*

### Scene 3: GitHub has a bad day

**Clerk:** The decision is filed. The first task, though: GitHub says no.

**Narrator:** The clerk doesn't go on. It fails, and writes down what is there and what isn't.

**Person:** So I start it again tomorrow?

**Clerk:** Yes. What is there, I leave alone.

*GitHub refuses an issue, The same issues again*

### Scene 4: Nobody has looked yet

**Person:** The task is filed. Factory, write its change!

**Narrator:** The factory refuses. A machine wrote that task, and no person has touched it since.

**Person:** Fair enough. I read it, make one sentence clearer, and now it goes.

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
