## Summary

We want the factory to build software in Rust, and not only in Go. An agent works in a sandbox, and the sandbox's definition
says which files it sees. It doesn't say which tools are there, because every agent gets the same ones, and they are for Go. So
we change two things. The definition also names the image with the tools. And a Task can name its sandbox, for example Rust.
What if it names none? Then it is built as today, so nothing changes for the work we have now. Does the factory have to know
what Rust is? No. To the factory it is just the name of a sandbox. So what could go wrong? Someone can forget to name the
sandbox. Then the agent looks at a Rust project with the tools for Go, and that run is wasted. If you say yes, nothing looks
different at first. The sandbox for Rust comes with the next two changes.

## Choices

- **The Task names the sandbox.** The workflow reads the issue, where the Task already names its change. In loom and tackler
  nobody writes anything. In dialekt each Task gets two more lines, until there is a reason to make it easier.
- **Not a list of repositories with their sandboxes.** That would save those two lines in dialekt, and it would tie each
  repository to one sandbox. A repository can hold both Go and Rust.
- **Not from the files in the repository.** Then loom would have to know which file belongs to which language, and it would
  still have to ask when there are two.
- **The reviews stay in the sandbox they have.** So the reviewers of a change in Rust read it, and can't run its tests. The
  agent that builds it runs them, and so does ci. The same goes for the steps that only write text.
- **A definition of its own for each step in a sandbox,** and not one definition with parts that depend on the sandbox. The
  file then says all that the agent gets. Its instructions are there twice.
