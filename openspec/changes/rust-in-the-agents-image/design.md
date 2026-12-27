## Summary

We want the factory to build software in Rust. Today its agents can write Rust code, but they can't build it or test it,
because the container image they work in has only the tools for Go. This change makes an image for Rust. It has Rust, its
tools for checking code, and the C compiler that Rust needs to finish a program. An agent has no network. So where do the
packages come from that a project uses? Rust looks for them in a folder beside the code, and filling that folder is the next
change. So what could go wrong? The image is large, so an agent that works in Rust starts a little later. Work in Go doesn't
notice, because its image stays the same. If you say yes, the factory gets one more image to keep up to date. It is used once
it is published and named in the factory's list, which is a small step of its own.

## Script

Setting: a step for a Task in Rust. Its agent works in the image for Rust, without a network.

Actors: Narrator; Agent, which makes the change; Cargo, Rust's own build tool.

### Scene 1: The agent runs the tests

**Agent:** I have changed the code. Cargo, run the tests.

**Cargo:** The code uses a package from outside. I find it in the folder beside the code, and I build both. The tests pass.

**Narrator:** What Cargo builds goes in the agent's home folder and not beside the code. So it can't end up in the pull request.

*A Rust workspace with packages in vendor/, A build where the agent can write*

### Scene 2: The repository asks for another version of Rust

**Narrator:** The repository has a file that asks for a newer Rust than the image has.

**Cargo:** I can't download it, so I run the tests with the version I have.

**Narrator:** If the code needs something that only the newer version has, the build fails and says so. Then a person updates
the image.

*A workspace that names another Rust*

## Decisions

What the Task had already decided is in the proposal, with its reasons. This was left open:

- **The C compiler comes with what the image is built on.** `buildpack-deps:trixie` is a larger image than Rust needs, 238 MB
  packed more than `trixie-scm`, but it is pinned by one digest. Turned down: `apt-get install gcc` on `trixie-scm`, which
  is smaller and would take whatever version is there on the day.
- **No scenario for an archive with another hash.** `sha256sum -c` in the build stops it, as npm's hashes and the images'
  digests do for the other parts, which have no scenario either. A test would download the archive once more in each ci run.

## Risks

- A step for work in Rust waits for a download that is about 440 MB larger. → Only there, and once for each step.
- ci builds one more image in a job that may take 15 minutes. → The pull request shows whether that is still enough. A person
  raises the limit if not.
- Until the line for Rust is there, a step in a repository with Rust alone runs without it. → No Task in Rust is started before
  that.
- The agent that builds this can't run the image. → The proposal gives it the hashes, the digest and the settings that were
  tried, and ci runs the tests on its pull request.
