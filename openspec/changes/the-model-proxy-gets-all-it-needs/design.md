## Summary

The model proxy is the doorkeeper of our factory. It holds the key to the model, and it only hands that key to someone who can
prove who they are. But how does it know whose word to trust? In our tests, we tell it. In production we tell it nothing, and it
falls back on a list of its own. So what we test is not quite what we run. What changes? We always tell it, in both places: where
the model is, and whose word counts. If we forget one, it doesn't open the door at all, and it says what is missing. So what could
go wrong? The production side has to be told by hand, in a file that our agents can't touch. If that is forgotten, the whole
factory stands still, everywhere, until somebody adds it. It would fail loudly, though, and never hand the key to a stranger. If
you say yes, you also say that you will add those lines before the change goes in.

## Script

Setting: a machine that is about to let an agent work, and the door between the agent and the model.

Actors: Narrator; Job, which prepares the machine; Doorkeeper, the model proxy; Stranger, a server that claims to be the model.

### Scene 1: Something is missing

**Job:** Here is the key. Please open.

**Doorkeeper:** Where is the model? And whose word do I trust?

**Job:** You used to know that by yourself.

**Doorkeeper:** I used to guess. Now I stay closed, and I tell you both things that I miss.

**Narrator:** The agent never started, so nothing was lost but a minute.

*Several are missing*

### Scene 2: A stranger answers

**Job:** Here is the key, here is the address, and here is the list of those you may trust.

**Stranger:** Hello, I am the model. Here is my certificate. It has the right name on it.

**Doorkeeper:** The name is right. But nobody on my list has signed it. You get no request, and no key.

**Narrator:** In a test the list may be another one than in production. The doorkeeper reads both in the same way.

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
