## Why

We want the factory to build [dialekt](https://github.com/tunnel49/dialekt), which is written in Rust. Every step's agent
runs in one container image today, and that image has Go and no Rust. Rust needs about 440 MB, too much to download in every
step that has nothing to do with it. So Rust gets an image of its own, and first a step has to be able to run in another
image than today's.

Task: [loom#855](https://github.com/tunnel49/loom/issues/855), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

A step runs in the image for the language of its Task. A Task is in one language, while a repository can have several.

1. **The Task's change names the language,** in its proposal, under the heading `## Language`.
2. **When it names none, the file in the repository's root tells it:** `go.mod` tells Go. So in a repository with one
   language nobody has to write anything.
3. **When neither tells it, the step runs in the default image,** which is today's. So every step runs where it runs today until
   a second language is there.

When the change names a language that has no image, or names none and the root tells several, the step fails before an agent
starts, and says what to write.

This change adds no image. The one for Rust is [loom#846](https://github.com/tunnel49/loom/issues/846).

## How a step finds its image

`config/sandbox/agent-image` on loom's `main` gets a line for each language: its name, the file that tells it, and its image by
its digest. The first line is the default. With this change it has one line:

```
go go.mod ghcr.io/tunnel49/loom/agent@sha256:0744f458aaee8c201ee7a884b8e67c95256f7172a1bf41a625e46fedba709ca5
```

- The prepare job finds the language. It has the whole commit, reads the issue and its change, and has loom's `main` with this
  file. It hands the language on to the act job, which takes the image from its own checkout of loom's `main`.
- The name is the first line that isn't empty under `## Language` in the change's `proposal.md`, with or without backticks, as
  with `## Change` in an issue (`changeNamed`). It counts whatever is in the root. It holds for every step that is told a
  change: the build, its fixes and its reviews. The change is found as it is today, in the archive too.
- Only a file in the root of the commit tells a language, not one in another folder.
- A step that isn't told a change, such as `propose` and `discuss`, only reads and writes text. In a repository whose root tells
  several languages it runs in the default image.
- The code has no list of languages of its own.
- `propose` is asked to write the heading when the work is in another language than the one the root tells, or the root tells
  several. It is a paragraph of its own in `config/sandbox/propose.yaml`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A step runs in the image for its Task's language" and "A step whose language isn't known doesn't
  start its agent". Modifies "The act job gets the image pinned on loom's main", which speaks of one image.
- `propose-step`: adds "The propose step says which language the work is in".

## Impact

- `config/sandbox/agent-image`, `config/sandbox/propose.yaml`, `internal/prepare`, `internal/act` and `docs/sandbox.md`.
- The image, the workflow that publishes it, and the check that it was built on loom's `main` stay as they are. That check
  holds for every image that a step runs in.

By a person, with the image for Rust: a decision record that each language has an image of its own, that a Task is in one
language while a repository can have several, and that the change names the language where the root doesn't tell it.
