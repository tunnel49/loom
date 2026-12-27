## Summary

Today the agent that builds a change has to remember to test it. It usually does. But that takes turns, and it has to read every
result, even when all is well. So what changes? The ordinary tests run by themselves when the agent says that it is
done. If they pass, it never hears of them. If it broke something, it goes back to work, and knows what and why. And if a
test was already broken when it came? Then it isn't bothered, because the tests also run once before it starts. So what could go
wrong? An agent could try forever and lose all its work. That's why it is sent back only a few times, and never when it is nearly
out of turns or time. Then you get what it made, with a warning that names what still fails. It won't make builds much faster,
since that first test run takes time too. If you say yes, tests are no longer something the agent has to think of.

## Script

Setting: an agent builds a small change in its sandbox. A tester stands at the door.

Actors: Narrator; Agent, who builds the change; Tester, who runs the tests by itself; Owner, who reads the result.

### Scene 1: All is well

**Tester:** Before you begin, I ran everything once. Go ahead.

**Agent:** I'm done. Here is my report.

**Narrator:** The tester runs everything again. It all passes, so the door opens, and the agent never knows.

*Tests that pass*

### Scene 2: Something broke

**Agent:** I'm done.

**Tester:** Not yet. The greeting for an empty name fails now, and it didn't before. This is what it printed.

**Agent:** I see. I put it right, and here is my report again, all of it.

**Tester:** Now everything passes.

*An agent that breaks a test*

### Scene 3: It was broken already

**Tester:** One test failed before you came. I wrote it down.

**Agent:** I'm done.

**Tester:** That one still fails, but it isn't yours. You can go.

*A test that failed before*

### Scene 4: It can't be done

**Tester:** I have sent you back three times, and the same test still fails.

**Agent:** I can't get it to pass. My report says why.

**Tester:** Then go. I put a warning on the run.

**Owner:** So I have the work and the name of the test, and not just a run that failed.

*A test that never passes*

### Scene 5: Almost out of turns

**Agent:** I'm done, and I have hardly any turns left.

**Tester:** A test fails. But if I send you back now, you may be cut off, and everything you made is lost. So go, and I say which
one it is.

*Few turns left*

## The order of events

```mermaid
sequenceDiagram
  participant J as The act job
  participant T as The tests, in the agent's container
  participant A as The agent
  J->>T: starts the container
  T->>T: run once, and keep what fails
  T->>A: start
  A->>A: works
  A->>T: wants to end
  T->>T: run again
  alt something new fails, and there are tries, turns and time left
    T->>A: back to work, with names and output
  else
    T->>J: the agent ends, with what still fails
    J->>J: the patch, and a warning if something fails
  end
```

## Choices

- **When the agent wants to end, and not after each change.** The second stopped build changed files in 25 calls. At about
  20 seconds a run that is 8 minutes, where a build now spends 2 to 3. And code that is half done fails its tests, which the
  agent would have to read each time.
- **The tests run before the agent starts, also when nothing will fail.** Running them on the old code only after a failure would
  be cheaper, but it needs a copy of that code beside the workspace. A test that looks at who owns a file can then pass in the copy
  and fail in the workspace, and the agent would be blamed for it.
- **The definition names the folders, on loom's `main`.** Everything that shapes a step is there already. `FACTORY.md` tells an
  agent how to test, in words that no program should have to read.
- **Only `go test`.** ci runs neither `go vet` nor `gofmt`, and comparing what they said before and after is more code.
- **The step succeeds when tests still fail.** Failing it would throw the patch away. ci runs the tests again on the pull request.
- **Three times, 20 turns and 20 minutes are estimates.** The job ends after 30 minutes. A test run that starts at the last
  moment ends after 25, which leaves room for what the job does before and after. The first builds show whether they fit.
- **The agent could tamper with what the program keeps.** It would only fool its own run, and ci still tests the pull request.
