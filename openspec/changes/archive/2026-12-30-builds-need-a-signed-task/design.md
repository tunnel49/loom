## Summary

People can already approve a Task, and the approval is signed so that nobody can fake it. But nothing asks for it. The factory builds an approved
Task and one that nobody looked at in the same way. From now on it asks. For our project dialekt, nothing is built, corrected or reviewed until an
admin or a maintainer has approved the Task, and the page of the run says so when the approval is missing. All our other repositories go on as they
are, because they are on a list of exceptions. A new repository isn't on that list, so it needs approvals from its first day. So what could go wrong?
Somebody forgets to put a repository on the list, and its builds stop until it is added. And there is one gap you should know. If a Task is edited
after its approval, it is still built, and for now the factory still reads the edited text. Giving it the approved text is a later step. So you say
yes to this: no approval, no build, except where the list says otherwise.

## Where a build is stopped

```mermaid
flowchart TD
    form(["The form of build.yaml"]) --> which{"Which flow?"}
    which -- "build, fix, review" --> early{"On the list,<br/>or signed?"}
    early -- "no" --> stop(["The run fails and says why"])
    early -- "yes" --> flow["The Flow runs in Temporal"]
    which -- "task and all others" --> flow
    flow -- "starts a Step" --> prepare{"prepare: a Step without the rule,<br/>on the list, or signed?"}
    prepare -- "no" --> refused(["The Step fails, and<br/>the Flow says why"])
    prepare -- "yes" --> agent["The agent starts"]
```

## Choices

- **The list names the exceptions.** The other way round, a repository that somebody forgot or misspelt would be built without an approval, and nobody
  would notice. This way it is stopped, and the page says why.
- **The Steps without a signature are named too, and not those that need one.** So a new reviewer needs a signature without anybody thinking of it.
- **It is checked twice.** The check in `prepare` is the one that holds: every agent passes it, however its Flow began. Without it, the flow `task`
  would build a Task that nobody approved. The check before the Flow gives an answer at once, and that job needs the copy anyway.
- **The flow `task` starts without a copy.** Only the Flow finds out whether a design or a build is due. Asking for an approval first would stop
  designs, which need none. The price is a red message on the page of a run that only writes a design.
- **A job that is stopped doesn't finish a build that an earlier job left.** That build waits for the next job that gets past the check.
