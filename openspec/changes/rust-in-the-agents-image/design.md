## Summary

Our agents work inside a sealed box, and everything they need has to be in that box from the start. Today it has Go. It has
no Rust. So when one of our projects is written in Rust, an agent there can write code, but it can't build it or test it.
This change puts Rust in the box, together with the tools that check its style, and a C compiler, because Rust can't finish
a program without one. Does the box get a way out to the internet? No. If a project needs packages from outside, Rust looks
for them in a folder beside the code. Somebody has to fill that folder, and that is the next change, not this one. So what
could go wrong? The box gets a good deal bigger, and every agent carries it, also the ones that never touch Rust. And Go
could start to behave differently, because it uses a C compiler as soon as it finds one. So we tell it not to. If you say
yes, you say yes to one bigger box for everybody. Nothing changes for the agents on that day. They move into the new box
only when a person says so, in a step of its own.

## Script

Setting: the sealed box in which an agent works. There is no way out to the internet.

Actors: Narrator; Agent, which changes a project; Cargo, the tool that builds Rust; Go, the tool that was there before;
Builder, which makes the box.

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

### Scene 3: Go finds a new neighbour

**Go:** There is a C compiler in here now. I could use it.

**Narrator:** Nobody asked for that. Builds would take longer, and some would come out different from yesterday.

**Go:** But my instructions say no C. So I work as I always did.

**Agent:** And if I need it one day?

**Go:** Then ask me, and I'll use it.

*A Go module with a file for cgo*

### Scene 4: The wrong archive

**Builder:** I have downloaded Rust. Its fingerprint isn't the one I was given.

**Narrator:** Perhaps the download broke. Perhaps somebody changed it.

**Builder:** I can't tell, and I don't have to. I stop here, and there is no new box.

**Narrator:** The agents never notice. They go on in the box they have.

## Decisions

What the Task had already decided is in the proposal, with its reasons. This was left open:

- **`CGO_ENABLED=0` in the image.** Go turns cgo on by itself once it finds `gcc`. It would then compile C for packages such
  as `net` in each run, which starts with an empty cache, and take other files of a module than it does today. An agent that
  needs cgo, for `go test -race`, can still set it for one command. Turned down: leaving it to Go, since the Task wants Go
  to work as before.
- **No scenario for an archive with another hash.** `sha256sum -c` in the build stops it, as npm's hashes and the images'
  digests do for the other parts, which have no scenario either. A test would download the archive once more in each ci run.

## Risks

- The image grows by about 440 MB packed, and each step of each repository pulls it. → One image for all is how it is today.
- ci builds the image in two jobs that may take 15 minutes. → The pull request shows whether that is still enough. A person
  raises the limit if not.
- The agent that builds this can't run the image. → The proposal gives it the hashes, the digest and the settings that were
  tried, and ci runs the tests on its pull request.
