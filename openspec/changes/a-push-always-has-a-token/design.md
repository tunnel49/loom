## Summary

When an agent has finished its work, the last job of the step pushes the result to GitHub. Today that job knows two ways to
push. One signs in with a token, and that is the one we use. The other does without, and only our tests ever take it. So a
part of our tests shows that something works which we never do. What changes? There is one way to push, and it needs a token.
Without one, the job stops at once and says so, before GitHub hears anything. The tests get a token of their own, which opens
nothing. So what could go wrong? Another part of the same job asks for the design to be recorded, and it may run without a
token, since a recording is only an extra. If the new check caught that part too, we would lose the message that tells us why
there is no recording. The change therefore leaves it alone. If you say yes, our tests push the way we push, and a missing
token is called a missing token.

## Script

Setting: the last job of a step, with a patch that has passed its check.

Actors: Narrator; Job, which pushes the patch; GitHub; Test, which tries the job out.

### Scene 1: The side door

**Test:** I have no token. Can I push all the same?

**Job:** Today you can. I have a side door for that.

**Test:** Who else uses it?

**Job:** Nobody. Everyone else shows a token at the front.

**Narrator:** So the test has only ever shown that the side door opens. The change closes it, and gives the test a token of
its own.

*The branch moved*

### Scene 2: The token is missing

**Job:** The patch is good, and I am to push it. But my token is missing.

**Narrator:** Until now, the job would have gone to GitHub anyway, and shown whatever came back.

**Job:** I stop here, and I say what is missing. GitHub hasn't heard from me.

*A push without a token*

### Scene 3: As always

**Job:** I have a patch, and I have my token.

**GitHub:** I know that token. Your branch is here, and your pull request is open.

**Narrator:** For every run that works today, nothing is different.

*An issue becomes a pull request*
