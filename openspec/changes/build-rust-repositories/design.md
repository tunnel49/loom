## Summary

We want the factory to build software in Rust. In our Rust project its agent sees almost no files today, and can't run a single
test. This change adds a sandbox for Rust. Its definition says which files the agent sees, and that it works in the image with
Rust's tools. Before the agent starts, the factory also fetches the packages that the project uses, because the agent has no
network. Can the agent add a new package? No. A person does that first, as with Go. A whole new part of the project needs that
person too, since Rust writes it in the same list. So what could go wrong? The packages are fetched outside the sandbox, so
the project must not decide how. The factory takes them from the public Rust registry alone, and stops at anything else. It
also stops when a package has a file that is named like a secret, and one day that may be a harmless one. If you say yes, a
Task can ask for this sandbox. Work in Go is built as it is now.

## Script

Setting: our language project, which is written in Rust, and a Task that names the sandbox for Rust.

Actors: Narrator; Prepare, the job that gets a step ready; Agent, which builds the change in the sandbox.

### Scene 1: A change in Rust

**Prepare:** The project lists the packages it needs. I fetched them all, and each is the one on the list.

**Agent:** I have no network, but the packages are here. I changed the code, added a test and ran them all. They pass.

**Narrator:** The agent can read the list of packages, and can't change it.

*A commit that needs a package, The agent changes a Rust repository, What the agent can change in a Rust repository*

### Scene 2: A package from somewhere else

**Prepare:** One package on this list comes from someone's own address, and not from the public registry. The list has no
checksum for it, so nobody could tell if it had been changed. I stop here, and the log says which address it is.

*A package from somewhere else*

### Scene 3: A file that is named like a secret

**Prepare:** One package brings a certificate for its own tests. I never pass on a file with such a name, and without it Rust
would say that the package is broken. So I stop, and the log names the file.

*A package with a file named like a secret*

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

## Choices

- **The definition asks for Rust's packages, in one word.** The job that fetches them could also look for a `Cargo.lock` among
  the files that a step opens, as it does for `go.mod`. But the reviews open every file and build nothing. They would download
  packages for nothing, and stop when one can't be had.
- **A file named like a secret stops the run, and isn't let through under `vendor/`.** An exception would hand on the files of a
  published package, which are no secret. But the Task asks for the failure, and none of the packages of dialekt's trial version
  has such a file. When one is needed, the exception is a change of its own.
- **`Cargo.lock` stays closed for change, also for a new crate.** Opening it would let the agent write the hashes that the
  packages are checked against.
- **A `Cargo.lock` in another form stops the run, and isn't read more cleverly.** Cargo writes the file itself, always in the
  same form, so nobody meets this by accident. A reader of all of TOML would be a module more, to trust with the same question.
