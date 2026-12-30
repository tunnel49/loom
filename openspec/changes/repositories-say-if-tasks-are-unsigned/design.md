## Summary

Some of our projects are built without anybody signing off the work first. Which ones? Today that stands in a list in the factory's own
code, where nobody who works in one of those projects would look. From now on each project says it itself, with one label in the file
that describes it. Take the label away, and from then on its work needs a signed approval. If the label isn't there, or is
spelt wrong, or the file is missing, an approval is needed too, and the page of the run says which of these it was. So what could go wrong? The
factory now has to ask GitHub before each build. If GitHub doesn't answer just then, work that nobody signed is stopped, even in a
project that allows it, and somebody has to start it again. And six projects need their label before we switch over, or their builds stop
that day. If you say yes, you say yes to this: whoever can change a project's main branch decides whether its work needs an approval.

## Where the answer comes from

```mermaid
sequenceDiagram
  participant J as The job, of a Flow or a Step
  participant R as The repository's main
  participant S as signed-task
  participant G as Google Cloud
  J->>R: catalog-info.yaml?
  alt its own Location says allowed
    R->>J: no approval is needed
  else anything else, or no answer
    J->>J: says why on the page
    J->>S: is there a signed copy that counts?
    S->>J: yes, or the job stops here
  end
  J->>G: signs in
```

The flow `task` goes on without a copy, as before, since a design may be due. Its build step then stops in the same way.

## Choices

- **Git, and not GitHub's API.** The step that decides has no token, and giving it one means changing two workflow files. Without one, the
  API soon refuses shared runners, and each refusal would stop a build that is allowed. The price is that a whole commit is fetched for one file.
- **A label on another repository's `Location` doesn't count.** So a file that was copied lets nothing through.
- **One try, for at most a minute.** Starting the run again is enough when GitHub was away, until it shows that this happens often.
- **A notice, and a warning when the file can't be read.** The Flow gives a failed Step's errors as the reason, so an error here would mix with
  the action's own message, and would be wrong on a Task that is approved.
