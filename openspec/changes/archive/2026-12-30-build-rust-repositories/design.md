## Summary

We want the factory to build software in Rust. In our Rust project its agent sees almost no files today, and can't run a single
test. This change adds a sandbox for Rust. Its definition says which files the agent sees, and that it works in the image with
Rust's tools. Before the agent starts, the factory also fetches the packages that the project uses, because the agent has no
network. Can the agent add a new package? No. A person does that first, as with Go. A whole new part of the project needs that
person too, since Rust writes it in the same list. So what could go wrong? The packages are fetched outside the sandbox, so
the project must not decide how. The factory takes them from the public Rust registry alone, and stops at anything else. It
also stops when a package has a file that is named like a secret, and one day that may be a harmless one. If you say yes, the
factory gets a build workflow for Rust, and it takes the Tasks that say they are about Rust. Work in Go is built as it is now.

## Where the packages come from

```mermaid
sequenceDiagram
  participant C as The commit
  participant P as prepare, on GitHub's runner
  participant R as crates.io
  participant A as act, the agent's container
  C->>P: Cargo.lock
  P->>P: checks that every source is crates.io
  P->>R: cargo vendor, from an empty folder
  R->>P: the packages, checked against their hashes
  P->>P: checks for files named like a secret
  P->>A: the commit and vendor/, encrypted
  A->>A: cargo test, with no network
```

## Decisions

- **The definition asks for Rust's packages, in one word.** The job that fetches them could also look for a `Cargo.lock` among
  the files that a step opens, as it does for `go.mod`. But the reviews open every file, and their image has no Rust. They would
  download packages for nothing, and stop when one can't be had.
- **A file named like a secret stops the run, and isn't let through under `vendor/`.** An exception would hand on the files of a
  published package, which are no secret. But the Task asks for the failure, and none of dialekt's 17 packages
  has such a file. When one is needed, the exception is a change of its own.
- **`Cargo.lock` stays closed for change, also for a new crate.** Opening it would let the agent write the hashes that the
  packages are checked against.
- **A `Cargo.lock` in another form stops the run, and isn't read more cleverly.** Cargo writes the file itself, always in the
  same form, so nobody meets this by accident. A reader of all of TOML would be a module more, to trust with the same question.
- **The agent changes the specifications in `dialekt/`, and only reads those in `openspec/specs/`.** In a repository that writes
  its specifications in dialekt, the pull request that builds a Task writes its scenarios too. OpenSpec's are written by
  finalize, as today.
- **No Go in this sandbox.** dialekt has a Go package around its WebAssembly file, and a program in Go that releases it. A
  Task there needs both tool sets, and a Task has one. Those folders stay closed, and dialekt's own ci runs their tests.
