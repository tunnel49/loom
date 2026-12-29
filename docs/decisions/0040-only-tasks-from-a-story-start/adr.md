# The factory starts only Tasks that came out of a Story

**Decided:** In loom, a Task gets a design or a build only when the factory made it from a Story, or when somebody on a list
filed it. The list is `config/task-authors.yaml`, and is empty.

**For your Change**
- Work that you find on the way goes in a Story that says who it helps. A Task you file yourself isn't started.
- Don't add a second check of what a Task is good for. The question is asked once, of the Story.
- [0007](../0007-operators-role/adr.md) still says who may start an agent.

**Turned down**
- Asking each Task again who it helps: one more agent on the same input.
- A label or a line in the text that lets a Task through: whoever wants to get past can write it.
- A team on GitHub in place of the list: the job would need a right to read teams.

**Look again when** the first name goes on the list, since 0007 wants no names in config, or when `split` works on Stories in
other repositories.

**Evidence:** 2026-12-28. [loom#799](https://github.com/tunnel49/loom/issues/799) was filed and built by a session within
minutes, and nobody needed it.
