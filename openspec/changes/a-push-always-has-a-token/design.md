## Summary

We want our tests to push code to GitHub the way the factory really does. When an agent has finished, the last job of the step
pushes its work to a branch. The job has two ways to do that. One signs in with a token, and it is the one we use. The other has
no token, and only our tests use it. So those tests show that something works which we never do. With this change there is one
way, and it needs a token. Without a token the job stops and says so, before it asks GitHub anything. The tests get a token
that opens nothing. So what could go wrong? The same job also asks for the recording of a design, and that may go on without a
token. The change leaves that part alone. If you say yes, nothing changes for a run that works today.

## Script

Setting: the last job of a step. The agent's patch has passed its check.

Actors: Narrator; Finalize, the job that pushes the patch.

### Scene 1: The token is missing

**Finalize:** I am to push this patch, and my token is missing. I stop here.

**Narrator:** The log says that the token is missing. Until now the job would have asked GitHub anyway, and shown GitHub's
refusal.

*A push without a token*

### Scene 2: The token is there

**Finalize:** I sign in with my token, push the branch and open the pull request.

**Narrator:** That is as it was. What is new is that our tests now take this same way.

*An issue becomes a pull request, The branch moved*

