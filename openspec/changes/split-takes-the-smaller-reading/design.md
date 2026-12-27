## Summary

The factory reads a Story and makes Tasks from it. When the Story leaves something open, the factory picks an answer and tells you which.
That works well, until the open question is how much you asked for. Not long ago a Story asked for one thing to be checked. The factory found
several things that fitted the words, and made Tasks for every one of them. More than half of that work was never asked for, and somebody had
to sort it out. So what changes? When a Story can mean less or more, the factory now goes with less, and says so in the Task.
What could go wrong? You may have meant more. Then you see in the Task how you were understood, and you can ask for the rest. What if the
factory gets stingy, and drops things you did ask for? It is told to cover all of what is clear, and we will look at the next real Story to
see that it does. If you say yes, you may sometimes have to ask for more, and you will have fewer Tasks to throw away.

## Script

Setting: a Story in loom, "The greeting is checked for spelling". The program has a greeting for the morning, one for the evening and one for
guests.

Actors: the owner, the factory, and a narrator.

### Scene 1: One was enough

**Narrator:** The Story tells of a spelling mistake that somebody saw in the morning. It doesn't say which greeting it means.

**Factory:** I filed one Task, for the morning greeting. It assumes that you mean that one, since the mistake was seen there.

**Owner:** Right. Yesterday I would have had three Tasks, and closed two.

*Told to take the smaller reading*

### Scene 2: The owner meant more

**Factory:** This Task assumes that you mean the morning greeting alone.

**Owner:** No, I meant all three. I write that in the Story, and start the split again.

**Factory:** Now it is clear. The first Task is there already, so I file the other two.

*Told to take the smaller reading, A Story that says enough*

### Scene 3: Nothing to choose

**Narrator:** Another Story asks for every greeting to be checked, and names all three.

**Factory:** That can be read in one way only. I cover all of them, however many Tasks it takes.

*Told to take the smaller reading*

## Choices

- **The instructions say it, and nothing checks it.** Whether a Task goes beyond its Story takes judgement, and a person looks at each Task
  before it starts.
- **No word on which one to take when several readings are equally small.** The agent settles that as it settles everything else that is
  open: as it would suggest, with the reason in the Task.
- **What was left out gets no list of its own.** The Task says how the Story was read, and that is what a person has to correct. When
  the smaller reading needs no new Task at all, there is none to say it in, and only the step's run shows that there was nothing to file.

## The cases the instructions are written to

Agents vary, so one good run doesn't show that a case holds.

| Situation | What the agent has to do |
|---|---|
| The Story names one thing, and the repository has several that fit, as in loom#742 | Tasks for one of them, which say under `assumes` which one and why, and none for the others |
| The Story asks for all of them in so many words | Tasks for all of them |
| The Story is clear on how much it asks for, and leaves open how something behaves | Tasks for all of it, built on what the agent suggests, as today |
