## Summary

We want the factory to build software in Rust. Today its agents can write Rust code, but they can't build it or test it,
because the container image they work in has only the tools for Go. This change makes an image for Rust. It has Rust, its
tools for checking code, and the C compiler that Rust needs to finish a program. An agent has no network. So where do the
packages come from that a project uses? Rust looks for them in a folder beside the code, and filling that folder is the next
change. So what could go wrong? The image is large, so an agent that works in Rust starts a little later. Work in Go doesn't
notice, because its image stays the same. If you say yes, the factory gets one more image to keep up to date. No agent
works in it until the sandbox for Rust is there, which is the next change.

## Decisions

What the Task had already decided is in the proposal. This was left open:

- **The tools that aren't for Go come along:** Claude Code, git, `openspec` and `jq`, from the same stages as today's image.
  dialekt still has specs that OpenSpec checks. Temporal's server doesn't come along, since only loom's own tests need it.
- **x86_64 only,** as for Deno, jq and Temporal's server: the factory and ci run on nothing else. The Task has a hash for
  aarch64 too, which nothing would try.
- **The C compiler comes with what the image is built on.** `buildpack-deps:trixie` is 238 MB larger, packed, than
  `trixie-scm`, but it is pinned by one digest. Turned down: `apt-get install gcc`, which takes whatever version is there
  on the day.

## Risks

- A step in the sandbox `rust` waits for a download that is about 440 MB larger. → Only there, and once for each step.
- ci builds one more image. → The pull request shows whether the job's time limit is still enough. A person raises it if not.
