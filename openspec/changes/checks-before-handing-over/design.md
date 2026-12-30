## Summary

When our checks find new code that no test has run, they stop the pull request. But the agent that wrote the code has gone home by then, so to speak.
Somebody else has to read its way in, write the missing test, and have everything reviewed again. And that would happen with nearly every build. With
this change, the agent hears of it before it leaves. When it says that it is done, the tests run as they do today, and from the same run we learn which
of its new lines were never reached. A second look, by programs that search for common mistakes, tells it what they found. It can put things
right, or it can leave some and say why. The checks on the pull request still have the last word. What could go wrong? Some tests can't run where the
agent works, so it will hear of lines that are fine. It is told which tests those are, and has to judge for itself. Being stopped at the end will
become the normal case, so builds get longer, by some minutes for each new try. And an agent that has used up its turns when it hears of this loses its
work, as it does today with a failing test. Loom gets this first. If you say yes, most of these repairs move to the one who knows the code best.

## The order of events

```mermaid
sequenceDiagram
  participant A as The agent
  participant H as The hook
  participant L as The job's log
  loop each time it says that it is done
    A->>H: done
    alt no file changed since the last run
      H-->>A: nothing, and it ends
    else
      H->>H: tests, once, measuring what they run
      H->>H: for a folder that passed: untested lines, then linters
      H->>L: the tests' result, then the numbers
      alt something to put right
        H->>A: failing tests, lines, findings, and to give the whole report again
      else
        H-->>A: nothing, and it ends
      end
    end
  end
```

## Choices

- **`config/golangci.yaml` switches on both looks.** The Task says loom first, and the Step has one definition for all repositories. This file is what
  loom has and the others lack, so it needs no new setting. A repository that adds the file later gets both, so it should want the rule on untested
  lines too.
- **Only findings that weren't there before.** Ci doesn't run the linters yet, and loom's code still has old findings, which another Task deals with. An
  agent that heard of all of them would repair what nobody asked for. Looking only at changed lines would miss an old function that grows.
- **golangci-lint is compiled from its Go module.** The other programs in the image are releases with a pinned SHA-256. This one's couldn't be looked up
  where this was written, without a network. Go's checksum database gives the same certainty that a version is what everyone else gets, and nobody has to
  look up a number. It costs some minutes in each build of the image. It hasn't been tried. If a person prefers the release, its SHA-256 has to go into
  the proposal before the build.
- **Lines only once a folder's tests pass.** A test that stops halfway leaves lines behind that it would have reached.
- **The agent judges which lines only ci can run.** Nothing can tell what a test that didn't run would have reached.
- **The price of measuring.** The tests run once in the hook. But a run that measures can't use the results of one that the agent started itself a
  moment before, and any change makes all of them run again. In the agent's container that was about 5 minutes for the root and `build/` together.
