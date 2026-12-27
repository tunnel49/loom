## Summary

We want the factory to build software in Rust, and not only in Go. An agent works in a sandbox, and the sandbox's definition
says which files it sees. It doesn't say which tools are there, because every agent gets the same ones, and they are for Go. So
we change two things. The definition also names the image with the tools. And a Task can name its sandbox, for example Rust.
What if it names none? Then it is built as today, so nothing changes for the work we have now. Does the factory have to know
what Rust is? No. To the factory it is just the name of a sandbox. So what could go wrong? Someone can forget to name the
sandbox. Then the agent looks at a Rust project with the tools for Go, and that run is wasted. If you say yes, nothing looks
different at first. The sandbox for Rust comes with the next two changes.

## Script

Setting: a Task in our language project, once there is a sandbox for Rust.

Actors: Narrator; Workflow, which starts each step of a build; Sandbox, the run in which the agent works.

### Scene 1: The Task names its sandbox

**Workflow:** This Task says that it is built in the sandbox for Rust. I start the step there.

**Sandbox:** Then I take the definition for Rust. It says which image I run, and which files the agent may change.

**Narrator:** Later a reviewer finds a fault, and the workflow starts a fix. It runs in the same sandbox.

*A Task that names a sandbox, A fix for a Task that names a sandbox, A definition that names its image*

### Scene 2: The Task names none

**Workflow:** This Task doesn't name a sandbox. I start the step as I always have.

**Narrator:** That is every Task we have today.

*A Task that names no sandbox, A definition that names no image*

### Scene 3: There is no such sandbox

**Sandbox:** The Task names a sandbox that I have no definition for. I stop before the agent starts, and I say which file is
missing.

*A sandbox that has no definition*

## Choices

- **The Task names the sandbox.** The workflow reads the issue, where the Task already names its change. In loom and tackler
  nobody writes anything. In dialekt each Task gets two more lines, until there is a reason to make it easier.
- **Not a list of repositories with their sandboxes.** That would save those two lines in dialekt, and it would tie each
  repository to one sandbox. A repository can hold both Go and Rust.
- **Not from the files in the repository.** Then loom would have to know which file belongs to which language, and it would
  still have to ask when there are two.
- **The reviews stay in the sandbox they have.** Their agents read the change and don't build it. The same goes for the steps
  that only write text.
- **A definition of its own for each step in a sandbox,** and not one definition with parts that depend on the sandbox. The
  file then says all that the agent gets. Its instructions are there twice.
