## Summary

Today the agent that builds a change starts the tests itself. That takes turns, and it decides when to look. So what changes? After
every turn in which it changed a file, a hook runs the ordinary tests. The agent gets the result right there, with the turn it just
took. If all is well, that is one short line. If something fails, it sees what, and why. And then? That is up to the agent. The hook
never stops it, and never sends it back. So what could go wrong? The tests take time, also after a change that is only half done.
A large build may take a few minutes longer. And the agent can still hand over code that fails. But then the checks on the pull
request catch it, just as they do now. If you say yes, the agent always knows how the tests stand, without asking.

## Script

Setting: the step implement builds a change in its sandbox.

Actors: Narrator; Agent, who builds the change; Hook, which runs the tests.

### Scene 1: A change that works

**Agent:** I add the new function, and a test for it.

**Hook:** The files changed, so I run the tests. The tests pass.

**Agent:** Good. On to the next part.

*A change that keeps the tests passing*

### Scene 2: A change that breaks something

**Agent:** I rename a field.

**Hook:** One test fails now: the one that reads a definition. This is its output.

**Agent:** I see, it still uses the old name. I put that right in my next turn.

*A change that breaks a test*

### Scene 3: The agent ends anyway

**Hook:** The same test fails.

**Agent:** I can't solve this one. I end here, and my report says so.

**Narrator:** Nothing holds the agent. Its work becomes a pull request, and the checks there fail on that test, as they do today.

*The agent ends while a test fails*

## The order of events

```mermaid
sequenceDiagram
  participant A as The agent
  participant H as The hook
  loop every turn
    A->>A: uses its tools
    opt a file changed
      H->>H: runs the tests
      H->>A: the result, with the tools' results
    end
  end
```

## Choices

- **The tests run after every change, also a half-done one.** Go runs again only the packages that a change touches. After a change,
  `internal/finalize` takes about 26 seconds in the sandbox, `internal/act` 14, `internal/prepare` 6 and `build/` under 5. The largest
  build so far changed files in 25 turns, which comes to an estimated 6 minutes of tests. Its agent spent 4 minutes on them
  itself, and the job, which took 13, has 30.
