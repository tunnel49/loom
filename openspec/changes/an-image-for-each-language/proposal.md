## Why

Every step in every repository runs in one image, which has Claude Code, git and Go. The factory is to build
[dialekt](https://github.com/tunnel49/dialekt) next, which is written in Rust, and can't run its tests without Rust and the C
compiler that Rust links with. In the one image these would add about 440 MB, which each step in each Go repository would
download for nothing, and the next language would add its own. With an image for each language, a step gets only the tools
that its work needs.

Task: [loom#855](https://github.com/tunnel49/loom/issues/855), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

A step runs in the image for the language of its Task. A repository can have several languages; a Task is in one. The
Task's change can name it. When it doesn't, the file in the repository's root tells it, so in a repository with one language
nobody has to write anything. A repository with no language that the factory knows gets the base that all these images
share, which has Claude Code, git and the user that the agent runs as. The image for Go, the only language so far, is the
base with Go.

## The images

`images/agent/Containerfile` defines all of them, as build targets:

| Target | Holds | Published as, once the workflow is changed |
|---|---|---|
| `base` | Claude Code, git, the user | `ghcr.io/tunnel49/loom/agent-base` |
| `go` | the target `base`, and Go | `ghcr.io/tunnel49/loom/agent-go` |

- `go` is the last stage in the file. The workflow builds without naming a target until it is changed, and so goes on
  publishing an image with Go as `ghcr.io/tunnel49/loom/agent`.
- The stage that Go is copied from is called `go` today, and needs another name.
- The line `FROM docker.io/library/node:…@sha256:…` keeps its form: `internal/finalize/archive.go` reads the image from it.
- What the images hold, and the versions, stay as they are.

## Which image a step runs in

`config/sandbox/agent-image` has a line for each image. The base's holds the word `base` and the image by its digest. A
language's holds its name, the file that tells it, and its image. With this change the file holds today's image twice:

```
base ghcr.io/tunnel49/loom/agent@sha256:0744f458aaee8c201ee7a884b8e67c95256f7172a1bf41a625e46fedba709ca5
go go.mod ghcr.io/tunnel49/loom/agent@sha256:0744f458aaee8c201ee7a884b8e67c95256f7172a1bf41a625e46fedba709ca5
```

The prepare job finds the language, since it has the whole commit, reads the issue and its change, and has loom's `main` with
this file. It hands the language on to the act job, which takes the image from its own checkout of loom's `main`. In this
order:

1. **The change names it:** the first line that isn't empty under the heading `## Language` in the change's `proposal.md`, with
   or without backticks, as with `## Change` in an issue (`changeNamed`). It counts whatever is in the root, so work in a
   language that has its files in another folder can be done too. This holds for every step that is told a change, so for the
   build, its fixes and its reviews alike. The change is found as it is today, in the archive too.
2. **Else the root tells it:** the one file of the list that is in the root of the commit. A file of that name in another
   folder doesn't count.
3. **Else the base,** when the root has none of the files. When it has several, a step that is told a change fails, and one
   that isn't gets the base: `propose` and `discuss` only read and write text.

- The code has no list of languages of its own. A new one gets its line when its image is published. Until then a repository
  with its file gets the base, and a change that names it is refused.
- `propose` is asked to write the heading when the work is in another language than the one the root tells, or the root tells
  several. It is a paragraph of its own in `config/sandbox/propose.yaml`.

## Limits to hold to

- The check of where an image comes from stays as it is, for every image: loom, its `main` and the workflow
  `.github/workflows/agent-image.yaml`.
- Only the image that the step runs in is checked and pulled.
- `.github/` can't be changed. No image is built or published by this change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `propose-step`: adds "The propose step says which language the work is in".
- `agent-sandbox`: adds "A step runs in the image for its Task's language", "A step whose language isn't known doesn't start
  its agent" and "The agent's images share one base".
  Modifies "Only an image built on loom's main runs" and "The act job gets the image pinned on loom's main", which speak of
  one image, and "The agent builds and tests Go itself", which now holds only in the image for Go.

## Impact

- `images/agent/Containerfile`, `config/sandbox/agent-image`, `config/sandbox/propose.yaml`, `internal/prepare`, `internal/act`,
  `internal/container` and `docs/sandbox.md`.
- The tests that build an image or start the agent's container need Podman and gVisor. They skip themselves in the
  sandbox of the agent that builds this change, and run in ci.
- A repository whose only `go.mod` is in a subfolder keeps Go until the base's new digest is in `config/sandbox/agent-image`,
  and has none after that.

By hand, after this, in this order. Until both are done, every step runs in today's image:

1. **`.github/workflows/agent-image.yaml`** builds the targets `base` and `go` of `images/agent/` in one job, so that they
   share the base's layers. It pushes each by digest under its name in the table above, attests each, and checks each as the
   act job will. It keeps its file name, which that check asks for. A new package starts out private, as today's is, and the
   act job's token can read it. From then on the requirement "The agent's image comes only from loom's main" holds for each
   image; its words stay as they are.
2. **`config/sandbox/agent-image`** gets the two new digests, both from the same run, so that Claude Code has one version.

Also by a person: a decision record that each language has an image on the shared base, that a Task is in one language while
a repository can have several, and that the change names the language where the root doesn't tell it. The changes for Rust
rest on it.

Not in this change: Rust ([loom#846](https://github.com/tunnel49/loom/issues/846),
[loom#845](https://github.com/tunnel49/loom/issues/845)) and OpenTofu ([loom#458](https://github.com/tunnel49/loom/issues/458)).
