## Summary

When the factory builds something, it needs the right tools, and today the text of the task decides which ones. With this change,
the person who starts a build can name the build workflow, and that choice wins over the text. Does the task remember it? No. The
choice holds for that one build and is written down nowhere in the task, so the next build starts afresh. And if somebody names a
workflow that we don't have? Then nothing is built, and the page lists the ones there are. What could go wrong? Somebody can
choose the wrong tools, and then one run is wasted. And a correction to the finished work still goes by the text. So if you choose Rust
for a task that doesn't mention it, the build gets the tools for Rust, and a later correction gets those for Go. Nothing looks
different at first, because the form still needs a field for the choice, and that comes separately. This is the first of several
steps. While nobody chooses, the text still decides, as today. At the end the text says nothing about tools any more, and
nothing is built unless somebody chose. If you say yes, you say yes to this:
whoever may start a build may also choose its tools, in every repository, and no list limits that.

## How others do it, and where we differ

- **Codex** has the starter pick an environment from a list, with a default. We do the same, without a
  default in the end. Until the other ways to start a build have somebody who chooses, `## Code` decides where no workflow is named
  ([loom#1190](https://github.com/tunnel49/loom/issues/1190) removes it).
- **An Argo CD project** lists the destinations that it allows. We have no such list. There, a wrong destination changes a
  running system. Here, it wastes a run, and nothing gets in without the step's definition and a review.
- **A GitHub Actions job** names what it needs, waits when no runner fits, and fails after 24 hours. We fail at once. A runner
  can still turn up, but a name that isn't in our settings is a mistake, and the build would hold its repository while it waited.
- **GitHub's Copilot agent** has one setup file for each repository. We choose for each build, since one repository can hold
  several codebases.
- **Temporal's task queues** can send work to the right machine. Ours don't: a queue has the repository's name and serves to find
  the flow that is open there. The agent runs in a GitHub run that the flow starts, so the sandbox is chosen there.

## Choices

- **A build with another workflow is another build.** Say a lost job left a build with Rust, and the next job asks for the same
  Task with Go. It finishes the first and then runs its own, as it does for another commit. Ending with the first one's result would
  tell someone who asked for Go that all went well. The price: when the first one opened a pull request, the second can't push,
  and its run is wasted.
- **A wrong name stops the flow `task` too when only the design is due,** though the design needs no workflow. The mistake shows at
  once.
- **For any other flow the name has no effect,** as a commit has none for any flow but `review`.
