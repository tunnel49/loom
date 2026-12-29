## Summary

Today all tests run each time the agent that builds a change has touched a file. It runs them itself as well, so the same work is often done twice.
With this change it is left alone while it works. Only when it says that it is done do the tests run, once. If they pass, that was it. If
something fails, the agent hears what, and can still put it right. Or it says again that it is done, and then it may go, and the checks on the pull
request have the last word. So what could go wrong? A fault that used to show after a single turn may now show only at the end, when more has been
built on it. And an agent that hears of a failing test when it has used up its turns can't answer any more, so its run fails and its work is
lost, where today it would have been handed on. If you say yes, builds do less for nothing, and you can count in the log what the last look catches.

## The order of events

```mermaid
sequenceDiagram
  participant A as The agent
  participant H as The hook
  participant L as The job's log
  A->>A: works, and tests as it sees fit
  loop each time it says that it is done
    A->>H: done
    alt no file changed since the last run
      H-->>A: nothing, and it ends
    else the tests pass
      H->>L: they passed
      H-->>A: nothing, and it ends
    else some fail
      H->>L: which failed
      H->>A: names, output, and to give the whole report again
    end
  end
```

## Choices

- **Requirements are replaced, not modified.** Several of their scenarios go, and a modified requirement can't leave one out.
- **Claude Code has a limit of its own, which isn't reached.** It ends the turn after eight such messages in a row without a tool call. An agent that
  uses no tool changes no file, so it ends at the second "done".
- **The 900 seconds for the hook stay.** They hold for the root and `build/` together, and the tests mostly took 50 to 105 seconds in the
  sandbox. If they ever run out, the agent ends as if nothing had failed, and the log shows a run that was cancelled.
