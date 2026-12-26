# Core, adapters and scaffold

How loom's code meets the outside world, and how a test takes the outside's place. The rules are two decision records:
[what each part may hold](https://github.com/tunnel49/weave/pull/55) and
[how a scaffold grows](https://github.com/tunnel49/weave/pull/56). This page shows what they mean for loom.

**Status:** where loom is going. The code isn't there yet.

## The picture

```mermaid
flowchart TD
    start["Program's start<br/>reads the environment, puts the parts together"]
    test["Test<br/>puts the parts together"]
    core["Core<br/>decides everything, knows no configuration"]
    adapter["Adapter<br/>passes on, decides nothing"]
    real["The real thing<br/>GitHub, Cloud KMS, the model, Temporal"]
    scaffold["Scaffold<br/>behaves like the real thing"]

    start --> core
    test --> core
    core --> adapter
    adapter -- in production --> real
    adapter -- in a test --> scaffold
```

- **Core:** what loom does. What an answer means, paging, retries and giving up are decided here.
- **Adapter:** sends a request and hands back the answer. It is there so that the core can be plugged into either side.
- **Scaffold:** what stands in for the outside in a test, with its own specification and tests.
- **Program's start:** a command in `cmd/`. It reads the environment once and hands in addresses, keys, connections and
  what to work on.

A test hands in the same things with other values: another address, another key. Nothing is left out, so nothing tells
the core where it is.

## Today and later

| | Today | Later |
|---|---|---|
| Environment | Every job gets all of it and reads it in 244 places in the core | Read once, where the program starts |
| A missing value | Can mean "a test" (no token for a push) or "production" (no address for the model) | An error |
| Retries | Those for Cloud KMS sit in its adapter | In the core |
| Time | Some code has a clock that only tests set | A test runs on its own time, and the code has no clock for it |
| Stand-in for GitHub | In `internal/prepare/githubtest`, without a specification, open to the agent that writes the code | In `scaffold/`, with a specification, closed to that agent |

## Behaviour tests and dialekt

A scenario tests the core. It says what happens and never how the system is reached. The test puts the core and the
scaffold together, starts the core in the same process and looks at what came of it.

In dialekt, our own language for scenarios ([proposed](https://github.com/tunnel49/loom/pull/766)), the function behind a
sentence does that. So a specification stays the same when an address, a key or an adapter changes. The scaffold's own
specification can be written in the same language. There, the scaffold is what is tested.

## A scaffold in two parts

**This is a direction and not decided.** Nothing moves for now.

| Part | What it is | Where |
|---|---|---|
| Stand-in | Behaves like the real thing, such as GitHub. Has its own specification, and the dialekt sentences about GitHub. Knows nothing of any repo | Shared between repos, once it is mature |
| Test setup | Starts this repo's core and plugs the stand-in in. Has the sentences of the repo's own domain | In each repo |

Tackler has a stand-in for GitHub too, `internal/testsupport/githubapi`. The two on 2026-12-26:

| | loom | tackler |
|---|---|---|
| Size | About 500 lines | About 3,700 lines, and tests of its own |
| Knows its repo | Yes: fixed names, one issue, one pull request | Hardly: a test gives it the repos |
| Keeps what is written to it | No, it is only read | Yes, such as labels and rulesets |
| Can stay silent | No | Yes |

They share two requests: a person's role in a repo, and the list of pull requests. So tackler is the second repo already,
but there is little to share yet. Its stand-in is the better one to start from. What is decided now is only that a
stand-in stays free of what belongs to its repo. Sharing starts when one repo needs what the other's already does. It
then takes a Go module of its own, and a way for every repo to stay on the latest.

## What holds each rule

| Rule | Held by |
|---|---|
| The core reads no environment and opens no connection | A linter, switched on job by job. It can't tell a settings file from other files |
| Core and scaffold don't import each other | A linter can. No Task has it yet |
| No branch only for a test, and no decision in an adapter | Whoever reviews. No linter sees it |
| The code's agent can't change the scaffold | The step's definition, which doesn't open `scaffold/` for writing |
| A stand-in knows nothing of its repo | A linter sees imports. Names and assumptions take a reviewer |
| The scaffold behaves like GitHub | Its scenarios. For now a thread or a workflow compares them with GitHub's answers |
| The program's start is right | Only a real run ([loom#638](https://github.com/tunnel49/loom/issues/638)) |

## The order

**Scaffold**
1. [loom#786](https://github.com/tunnel49/loom/issues/786): the stand-in for GitHub gets its specification, silence and
   late answers included.
2. [loom#787](https://github.com/tunnel49/loom/issues/787): it moves to `scaffold/`, and agents ask for what it lacks.

**Core**
1. [loom#790](https://github.com/tunnel49/loom/issues/790): retries of Cloud KMS move into the core.
2. [loom#793](https://github.com/tunnel49/loom/issues/793): `prepare` reads its environment only at its start. It needs the
   linter from [loom#503](https://github.com/tunnel49/loom/issues/503), and shows the form for the rest.
3. [loom#794](https://github.com/tunnel49/loom/issues/794), [loom#795](https://github.com/tunnel49/loom/issues/795) and
   [loom#796](https://github.com/tunnel49/loom/issues/796): `finalize`, `act` and `build`, each with a value that may no
   longer be missing.
4. The other jobs, under [loom#792](https://github.com/tunnel49/loom/issues/792).

The two lists don't wait for each other. The stand-ins for Cloud KMS and the model, and those for GitHub inside other
tests, stay where they are until the first one has shown that this works.
