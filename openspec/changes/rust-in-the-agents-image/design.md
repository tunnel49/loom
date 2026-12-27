## Summary

Our agents work inside a sealed box, and everything they need has to be in that box from the start. There is a box for Go,
and a plain one. There is none for Rust. So when one of our projects is written in Rust, an agent there can write code, but
it can't build it or test it. This change makes a third box, with Rust, the tools that check its style, and a C compiler,
because Rust can't finish a program without one. Does the box get a way out to the internet? No. If a project needs packages
from outside, Rust looks for them in a folder beside the code. Somebody has to fill that folder, and that is the next change,
not this one. So what could go wrong? This box is a good deal bigger than the others, and an agent that needs it waits a
little longer for it. The agents that never touch Rust don't notice, because they keep the box they have. If you say yes, you
say yes to one more box to look after. No agent moves into it on that day. That takes a person who says so, in a step of its
own.

## Script

Setting: the sealed box in which an agent works. There is no way out to the internet.

Actors: Narrator; Agent, which changes a project; Cargo, the tool that builds Rust; Porter, who hands out the boxes; Builder,
which makes them.

### Scene 1: The first Rust project

**Agent:** I have changed some Rust code. Cargo, please run the tests.

**Cargo:** This project uses a package that somebody else wrote. Normally I would download it.

**Narrator:** But there is nothing to download from.

**Cargo:** I have a note here that says where to look instead. A folder, right beside the code. And there it is. I build
both, and your tests pass.

**Agent:** And what you built? I don't want that in my change.

**Cargo:** It's in your home folder. That is thrown away when you leave.

*A Rust workspace with packages in vendor/, A build where the agent can write*

### Scene 2: The project wants another Rust

**Narrator:** Another project has a file that asks for a newer Rust than the one in the box.

**Agent:** Will you go and fetch it?

**Cargo:** No. I am the only Rust here, and nothing in this box fetches another. I run your tests with what I am.

**Narrator:** And if the code really can't do without the newer one? Then Cargo refuses, and says why.

*A workspace that names another Rust*

### Scene 3: The right box

**Porter:** Your project has Rust's own file at the top. Here is the box for Rust.

**Agent:** And the one who works on the Go project next door?

**Porter:** Gets the box for Go. Nothing has changed there, and it is as light as ever.

**Narrator:** And before the box for Rust has been made?

**Porter:** Then I have nothing to give you. I say so at once, and you don't start in the wrong one.

*A step in a Rust repository, No image for Rust yet*

### Scene 4: The wrong archive

**Builder:** I have downloaded Rust. Its fingerprint isn't the one I was given.

**Narrator:** Perhaps the download broke. Perhaps somebody changed it.

**Builder:** I can't tell, and I don't have to. I stop here, and there is no new box.

**Narrator:** The agents never notice. They go on in the box they have.

## Decisions

What the Task had already decided is in the proposal, with its reasons. This was left open:

- **The C compiler comes with what the image is built on.** `buildpack-deps:trixie` is a larger image than Rust needs, 238 MB
  packed more than `trixie-scm`, but it is pinned by one digest. Turned down: `apt-get install gcc` on the shared base, which
  is smaller and would take whatever version is there on the day.
- **No scenario for an archive with another hash.** `sha256sum -c` in the build stops it, as npm's hashes and the images'
  digests do for the other parts, which have no scenario either. A test would download the archive once more in each ci run.

## Risks

- A step in a Rust repository waits for a download that is about 440 MB larger. → Only there, and once for each step.
- ci builds one more image in a job that may take 15 minutes. → The pull request shows whether that is still enough. A person
  raises the limit if not.
- A Go repository in which someone puts a `Cargo.toml` in the root has two languages, and its steps stop. → That is what the
  change before this one decided, and the message names both files.
- The agent that builds this can't run the image. → The proposal gives it the hashes, the digest and the settings that were
  tried, and ci runs the tests on its pull request.
