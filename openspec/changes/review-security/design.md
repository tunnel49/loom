## Summary

When the factory has built a change, several reviewers look at it. Most of them ask whether it will work. But a change can work
perfectly and still leave a door open. Who looks for that? Today it is one reviewer, who also looks for everything else. So what
changes? There is one more reviewer, and it has a single question. What can somebody do now that they couldn't do before, and
shouldn't be able to? And it has to say who, and how, so that you can judge it without being an expert. Does it tell you about
every old weakness too? No, only about what this change opens. So what could go wrong? It can miss something, and it can raise
a false alarm, which holds the change until you close it. What it says is public, too, on a change that isn't merged yet. If you
say yes, each change of the factory's own code is looked at once by somebody who thinks of nothing but misuse.

## Script

Setting: the factory has built a change to its own code, and the reviewers take their turns.

Actors: Narrator; Reviewer, who asks whether it works; Guard, the new reviewer; Owner, who decides.

### Scene 1: It works, and the door is open

**Reviewer:** Comments now reach the agent much faster. I tried to think of a way in which that fails, and I found none.

**Guard:** I ask something else. Who can write such a comment? Before, only people we trust. Now it is anyone with an account,
because the check is gone. A stranger writes a comment, and our agent does what it says.

**Owner:** That I understand. It doesn't go in like this.

*The question about security, A way in that the change opens*

### Scene 2: Nothing to say

**Guard:** This change gives new names to old things. Nobody can do more than yesterday, so my list is empty.

**Owner:** There is an old weakness right beside it. Did you see that?

**Guard:** It was there before, so it isn't about this change. I was asked what is new.

### Scene 3: The guard doesn't come

**Narrator:** The next change is about passwords, and the guard's model won't talk about it.

**Reviewer:** I have looked at it all the same, and so have the others.

**Narrator:** The page of the run says that the guard is missing, and why. So the owner knows that nobody asked that question.

*The reviewer's model refuses*

## Choices

- **The model of the step `review`, not another.** What this reviewer adds is its question. On another model, nobody could tell
  whether a finding came from the question or from the model.
- **No field for who and how in a finding's form.** All reviewers share the form, and the finding's text has room for both. The
  form couldn't tell a good answer from an empty one either.
