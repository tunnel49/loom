## Summary

We want to be told when a change to the factory lets an agent reach one of our tokens. The agent works in a container that gets
none, and we built it that way. Does a test check that? Hardly. The one we have looks in a single place, where the most
important token wouldn't show even if it were there. With this change, a test starts the container and searches it from the
inside: every process, the home folder, and every file that the agent can read. It fails when it finds a token. How do we know
that it searches well? In a second run we put made-up tokens there ourselves, and it has to find each of them. So what could go
wrong? When the factory gets a new kind of token, a person has to add it to the test. If you say yes, nothing in the factory
works differently, and each pull request is checked for this.

## Script

Setting: a pull request that changes the factory's code. Its checks are running.

Actors: Narrator; Test, which starts the agent's container and searches it.

### Scene 1: No token is found

**Test:** I gave the job made-up tokens, and started the agent's container. I found none of them in there.

**Test:** Then I put them in, and searched again. This time I found every one.

**Narrator:** So the first answer can be trusted.

*A program looks for the job's tokens*

### Scene 2: A change lets a token in

**Narrator:** Another pull request passes all of the job's settings on to the container, and one of them is a token.

**Test:** I found it in the environment of a process. I fail, and I say which token it is and where it was.

*A program looks for the job's tokens*

