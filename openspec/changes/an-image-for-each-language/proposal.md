## Why

Every step in every repository runs in one image, which has Claude Code, git and Go. The factory is to build
[dialekt](https://github.com/tunnel49/dialekt) next, which is written in Rust, and can't run its tests without Rust and the C
compiler that Rust links with. In the one image these would add about 440 MB, which each step in each Go repository would
download for nothing, and the next language would add its own. With an image for each language, a step gets only the tools
that its work needs.

Task: [loom#855](https://github.com/tunnel49/loom/issues/855), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

A step runs in the image for the language of its repository, or in the base that all these images share when the repository
has no language that the factory knows. The base has Claude Code, git and the user that the agent runs as. The image for Go,
the only language so far, is the base with Go.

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

`config/sandbox/agent-image` has a line for each image: `base`, or the name of the file that tells the language, then a space
and the image by its digest. With this change it holds today's image twice:

```
base ghcr.io/tunnel49/loom/agent@sha256:0744f458aaee8c201ee7a884b8e67c95256f7172a1bf41a625e46fedba709ca5
go.mod ghcr.io/tunnel49/loom/agent@sha256:0744f458aaee8c201ee7a884b8e67c95256f7172a1bf41a625e46fedba709ca5
```

- The act job looks for the named files in the root of the commit that the prepare job packed, not in the agent's workspace,
  which holds only what the step's definition opens. A file of that name in another folder doesn't count.
- The code has no list of languages of its own. A new one gets its line when its image is published, and until then its
  repositories get the base.
- A Task is in one language. When the commit's root has several of the named files, the step fails before it logs in to the
  registry. No repository has two today. Letting a Task say which language it is in is a change of its own.

## Limits to hold to

- The check of where an image comes from stays as it is, for every image: loom, its `main` and the workflow
  `.github/workflows/agent-image.yaml`.
- Only the image that the step runs in is checked and pulled.
- `.github/` can't be changed. No image is built or published by this change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A step runs in the image for its repository's language" and "The agent's images share one base".
  Modifies "Only an image built on loom's main runs" and "The act job gets the image pinned on loom's main", which speak of
  one image, and "The agent builds and tests Go itself", which now holds only where `go.mod` is in the root.

## Impact

- `images/agent/Containerfile`, `config/sandbox/agent-image`, `internal/act`, `internal/container` and `docs/sandbox.md`.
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

Also by a person: a decision record that each language has an image on the shared base, that a file in the commit's root
tells the language, and that a Task is in one language. The Task decided this, and the changes for Rust rest on it.

Not in this change: Rust ([loom#846](https://github.com/tunnel49/loom/issues/846),
[loom#845](https://github.com/tunnel49/loom/issues/845)) and OpenTofu ([loom#458](https://github.com/tunnel49/loom/issues/458)).
