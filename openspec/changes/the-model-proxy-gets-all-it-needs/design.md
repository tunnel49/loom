## Summary

We want our tests to run the factory the way it really runs. The model proxy is the part that adds our Claude token to what an
agent asks the model. Before it sends the token, it checks that the server really is Anthropic's. In a test we tell the proxy
where the model is, and which certificates to trust. In production we tell it neither, and it uses values of its own. So our
tests never try the setup that guards the token for real. With this change, the proxy always has to be told both. When one is
missing, it doesn't start, and says which. So what could go wrong? The production values are two lines in a workflow file,
which a person has to add. Without them every step of the factory fails, in every repository. If you say yes, those lines go
in before the change is merged.

## Script

Setting: a step is about to start its agent.

Actors: Narrator; Act, the job that starts the agent; Proxy, the model proxy.

### Scene 1: The settings are missing

**Act:** Here is the token. Start, please.

**Proxy:** I have no address for the model, and no certificates to trust. I don't start.

**Narrator:** The job fails, and its log names both. Until now the proxy would have used values of its own.

*Several are missing*

### Scene 2: Another server answers

**Narrator:** Another server answers at the model's address. Its certificate has the right name, but it isn't signed by an
authority that the proxy was told to trust.

**Proxy:** I don't send the request, and the token stays with me.

*A server that isn't Anthropic's*

## Decisions

1. **Production's two values are set in the workflow, beside the job's other settings.** Turned down: a file under
   `config/sandbox/`, or values in `cmd/act`. The agent could write either, so nothing would be left to do by hand. But it would
   be a second place for settings, just before the Tasks that have the program read its environment once.
2. **Production hands in the public authorities' file of the job's own machine.** Turned down: naming the file inside the
   proxy's image, since a test's file comes from outside and there would be two ways again. A copy of the list in loom would grow
   old. Whoever can change the machine's file already controls the job that holds the token.
3. **All that is missing is named at once,** so that a wrong setup takes one run to put right.

## Risks

- The pull request is merged without the lines in the workflow, and every step fails. → The proposal gives the lines, and the
  agent's report has to repeat that they are needed. They work with today's code too, so they can go in first. No test checks
  for them: it would fail for the agent that builds this, which can't add them.
