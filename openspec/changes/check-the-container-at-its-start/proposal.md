## Why

An agent's container is what holds it, and nothing looks at the one that an agent gets. The job `act` checks only its own machine, for sudo and
Docker. Ci tries the container with the same code, but on another machine and at another time. If gVisor or one of the container's limits
were missing in a real run, the agent would start all the same, on the kernel of a machine that holds the token for the model. Nobody would see
it: neither the Step's definition nor the review of its pull request shows how the container ran. No such run is known, and nothing would have shown
one.

Task: [loom#1216](https://github.com/tunnel49/loom/issues/1216), part of [loom#1205](https://github.com/tunnel49/loom/issues/1205).

## What Changes

- Just before Claude Code starts, its own container is checked from inside, for every Step. Claude Code starts only when every check passes.
- There are five checks: that the container runs under gVisor, that the agent isn't root and can't become it, that it has no capabilities,
  that it finds no sudo, and that it finds no Docker.
- The log of `act` says of each check whether it passed, and why not.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`

## Limits to hold to

- The checks run in the container that Claude Code then starts in, as the same user, with the same rights and the same environment, and not in a
  second container. Claude Code still gets its command, its standard input and its environment as it does today.
- What checks comes from loom's `main`, as the hook that runs the tests does, never from the commit that the Step works on. The agent can't
  change it. It uses Go's standard library only, so that building it downloads nothing, and it runs in both images as they are now: their
  pinned digests stay.
- No setting, variable or flag turns a check off, for tests either.
- There are no checks but these five. How the container is started stays as it is, but for what brings the checks into it, and so does the
  check of sudo and Docker on the machine. The containers of the model proxy and of the patch aren't checked, since no agent runs in them.
- All checks together take a few seconds at most, so none searches the file system or waits for an answer.
- Each check is a small function of its own with its own test. That test runs in-process and needs no container. To add a check takes its
  requirement in the spec, that function and its test, and no change to the other checks.
- What the checks print doesn't get into what `act` reads as Claude Code's output.
- Nothing in `.github/` changes.

## What to know when building it

- Seen in an agent's container (the image for Go) on 2027-01-02: `uname -r` gives `4.19.0-gvisor`. In `/proc/self/status`, the four
  numbers of `Uid` are 64000, `Groups` is `64000 0`, `CapInh`, `CapPrm`, `CapEff`, `CapBnd` and `CapAmb` are all zeros, and `NoNewPrivs` is 1.
  There is no `sudo`, and nothing at `/var/run/docker.sock`.
- The image has programs such as `su` and `mount` that belong to root and have the setuid bit. `no_new_privs`, which the container is started with,
  is what keeps them from making the agent root.
- `unshare -r id` shows user id 0 there. That is root only in a user namespace that the agent made for itself: it still can't read
  `/etc/shadow`. It is so in every agent's container today and doesn't count as becoming root.
- The sandbox of the agent that builds this is such a container itself, so all checks pass there. On ci's machines they don't, since most tests
  run there without gVisor. So a test gives a check the values to look at, and doesn't take them from where it runs.
- Most tests of `internal/act` run the agent's command through a stand-in for `podman`, with no container around it. The ones with real containers
  skip themselves in the building agent's sandbox and run in ci. The agent's report says which those are.

## Impact

- `internal/act`, the code of the checks, `docs/sandbox.md` and `docs/design.md`.
- Every Step's job `act` builds one more small program before its agent starts, which takes some seconds.
- When a check fails on `main`, every Step of every repository stops there until loom is put right.

By hand:

- **After the merge:** the run of the Step `trial` that the merge starts on `main` shows in its log that all five checks passed, and its agent
  makes its change. Until then nobody knows how the checks go on a real machine of the job `act`, or in the image for Rust before its first
  Step.
- `.github/workflows/sandbox.yaml` lists the folders whose changes start `trial`. If the checks get folders of their own, a person adds
  them there.
