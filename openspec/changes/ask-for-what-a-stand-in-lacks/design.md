## Summary

When the factory writes code that talks to GitHub, its tests don't call the real GitHub. They talk to a stand-in, a small
program that answers as GitHub would. Today the agent that writes the code may also change that stand-in. So what happens when
it guesses wrong about GitHub? The code is wrong, the stand-in is wrong in the same way, and every test is green. With this
change, the agent can read the stand-in and no longer change it. If something is missing, it builds what it can, and asks. For
now, a person or a helper answers by hand. What could go wrong? The agent could build a little stand-in of its own, hidden in a
test. We would see that in the pull request, and then we would know. If you say yes, some builds take one more round, and we
learn whether agents can ask for what they need.

## Script

Setting: the factory builds a change that has to list who approved a pull request. The stand-in for GitHub knows nothing of
approvals.

Actors: Narrator; Builder, the agent that writes the code; Keeper, who looks after the stand-in; GitHub, the real one.

### Scene 1: Something is missing

**Builder:** My code asks who approved. The stand-in says it doesn't know the question.

**Narrator:** Yesterday the Builder would have taught it an answer, and gone on.

**Builder:** I can't change it. So I finish the rest, leave this task open, and write down what I need: this question, that
answer, and why.

*The agent tries to change a stand-in. What the implement step's agent is told*

### Scene 2: The keeper asks

**Keeper:** The Builder expects a list of names. GitHub, what do you say?

**GitHub:** I give a list of reviews. One person can be in it twice.

**Keeper:** Then that is what the stand-in will say too.

**Narrator:** The Builder goes on, and its first test fails. It had counted one person twice.

### Scene 3: A way around

**Builder:** It is quicker to write a tiny stand-in in my own test.

**Narrator:** Nothing stops it, yet. But it stands in the pull request, for all to see. That is what this trial is for.

## Why a folder of its own

Patterns in a step's definition follow `.gitignore`. There, an exception has no effect under a folder that is already open, so
`!/internal/prepare/githubtest/` after `/internal/` closes nothing. It was tried: the files stayed writable. Two other ways were
left out:

- **Open each folder in `internal/` by itself.** An agent could then no longer add a package there, which it needs to do.
- **A rule that rejects a patch with a change to the stand-in.** The agent would find out only after its work is done, and all
  of the patch would be lost.

A folder that no list names is closed by itself. With the stand-in moved and only the import paths changed, all of loom's
tests passed.
