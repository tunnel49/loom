## Summary

Today the factory can only build software written in Go. In our Rust project its agent sees almost nothing, and can't run a
single test. So what changes? Before the agent starts, the factory fetches the packages that the project lists. The agent then
changes the project's code and runs its tests, still without a network. Can it bring in a new package? No. A person does that
first, as with Go. And a whole new part of the project needs that person too, because Rust writes it in the same list. So what
could go wrong? The fetching happens outside the sandbox, so a project must not decide how it is done. The factory does it in
its own way, from the public Rust registry alone, and stops at anything else. It also stops when a package holds a file that
looks like a secret, and one day that may be a harmless one. If you say yes, the factory can work on Rust projects, and Go
projects are built as they are now.

## Script

Setting: a small project in Rust, and an issue that asks for a new greeting.

Actors: Narrator; Fetcher, who gets everything ready before the agent starts; Agent, who builds the change in the sandbox;
Owner, who looks after the project.

### Scene 1: The first change in Rust

**Fetcher:** The project lists the packages it needs. I got them all, and each is the one on the list.

**Agent:** I have no network, but everything is here. I changed the greeting, added a test and ran them all. They pass.

**Owner:** And the list of packages?

**Agent:** I could read it, not change it.

*A commit that needs a package, The agent changes a Rust repository, What the agent can change in a Rust repository*

### Scene 2: A project that needs nothing

**Fetcher:** There is nothing on this list but the project's own parts. So I fetch nothing.

**Agent:** That's fine. The tests run all the same.

*A commit that needs no package, The agent changes a Rust repository without packages*

### Scene 3: A package from somewhere else

**Fetcher:** One package on this list comes straight from someone's own address. The list has no fingerprint for it, so nobody
could tell if it had been swapped. I stop here, and I say which address it is.

**Owner:** Then I look for a published version first.

*A package from somewhere else*

### Scene 4: The project gives orders

**Narrator:** This project comes with settings. They say where to get packages, and which version of Rust to download.

**Fetcher:** I work from an empty room, so I never see them. I use my own tools and the public registry.

**Narrator:** The settings still reach the agent, unchanged. In the sandbox they can do no harm.

*A commit with its own settings*

### Scene 5: A file that looks like a secret

**Fetcher:** One package brings a certificate for its own tests. We never pass on a file with such a name. But without it, Rust
would say that the package is broken.

**Owner:** So what do you do?

**Fetcher:** I stop, and I name the file. Then you know why, and the agent doesn't lose an hour looking for a fault of its own.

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

- **A step gets the packages of its Task's language alone.** Go and Cargo both fill the folder `vendor/`, and each removes what
  the other put there. A folder of its own for each would need Go to be told where to look, and an agent has no use for the
  packages of a language that its image can't build.
- **A file named like a secret stops the run, and isn't let through under `vendor/`.** An exception would hand on the files of a
  published package, which are no secret. But the Task asks for the failure, and none of the packages of dialekt's trial version
  has such a file. When one is needed, the exception is a change of its own.
- **`Cargo.lock` stays closed for change, also for a new crate.** Opening it would let the agent write the hashes that the
  packages are checked against.
- **A `Cargo.lock` in another form stops the run, and isn't read more cleverly.** Cargo writes the file itself, always in the
  same form, so nobody meets this by accident. A reader of all of TOML would be a module more, to trust with the same question.
