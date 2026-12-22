## Context

The package is private, and GitHub has no API to change that (design D2b of
`add-agent-sandbox`). Until it is public or the image lives elsewhere (tackler#227), a job reads
it with the org secret `PACKAGES_READ_TOKEN`.

## Decisions

**The login lives in a folder of its own, removed after the pull.** Both `gh` (which reads the
image's digest from the registry) and Podman need the login. Both are pointed at one credentials
file in a temporary folder, not at the home folder's, so removing the folder removes the login.
Alternative: log in in a workflow step and log out in a later one; a failed step in between would
leave the login behind, and `go test` can't cover it.

**The pin is a file of its own, `config/sandbox/agent-image`,** holding the whole reference. It
isn't under `images/agent/`, where changing it would build a new image. A new image is used once
a pull request changes the pin.

**The workflow runs on `main` only,** when the pin or the code that pulls it changes, or by hand.
Pull requests don't run it, since it holds a secret. When the prepare job hands over a workspace,
a step's workflow will call it instead.
