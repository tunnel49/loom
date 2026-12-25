## Why

A test that a pull request adds for new behaviour, and that passes on the code from before it as well, doesn't show that
behaviour. ci is green either way, so today only a reader can notice, and the factory's agents write the tests together with
the code. Every problem that is found is also to become a test ([weave#17](https://github.com/tunnel49/weave/issues/17)), and
nothing tells whether a fix came with one. How often either happens hasn't been counted. A machine can find both, without an
agent.

Task: [loom#492](https://github.com/tunnel49/loom/issues/492), part of [loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

A new command, `cmd/new-tests`, runs the tests that a pull request adds on the code of the commit before it, and writes on
the run page:

- which of them pass there;
- apart from those, which of them don't compile or skip themselves there, since that says little;
- for a pull request titled `fix:`, that it has no test which fails without the fix, when that is so.

It only reports. None of this makes it fail or stops a merge, the last one included: a test may rightly pass before the change,
and a good test of a fix may use a function that the fix adds, so that it doesn't compile before. How often that happens isn't
known yet.

## Capabilities

### New Capabilities

- `new-tests`: adds "A new test that passes without the change is named", "A test that says little is listed apart", "A fix
  without a test that fails is named" and "A check that can't be made fails".

### Modified Capabilities

None.

## New sentences

The scenarios run as tests. Beside `the commit has no parent`, which the glossary has, they need these nine:

- `before the pull request, the file {} is:`: the commit before the pull request has this file, with this text. That commit
  also has a `go.mod` at its root.
- `after the pull request, the file {} is:`: the pull request adds this file or changes it, and it then has this text. A file
  that no such sentence names is as it was before.
- `the pull request has the title {}`: without this sentence it has the title `feat: greet`.
- `the new tests are checked`: the command `new-tests` runs on the pull request's commit, from its start to its end.
- `the run page lists as passing without the change:`: the command succeeded, and its list of the tests that pass there holds
  exactly these, one on each line.
- `the run page lists as saying little:`: the command succeeded, and its list of those tests holds exactly these, one on each
  line, each with the reason.
- `the run page says {}`: the command succeeded, and those words are in what it wrote on the run page.
- `the run page stays empty`: the command succeeded, and wrote nothing there.
- `the check fails and says {}`: the command failed, and those words are in its log.

## How it is started

In the root of a checkout of the pull request, with `git` and `go` on the `PATH`:

```
go run ./cmd/new-tests
```

- The checked-out commit is the pull request, and its first parent is the commit before it. In ci the checked-out commit is a
  merge of the pull request into `main`, so what `main` got in the meantime isn't taken for the pull request's.
- `TITLE` holds the pull request's title. Without it, as in the merge queue, nothing is said about a fix.
- `GITHUB_STEP_SUMMARY` names the file whose text GitHub shows on the run page. The command adds to it.

As with loom's other commands, `cmd/new-tests` only calls `Main` in `internal/newtests`, here
`Main(dir string, getenv func(string) string, stderr io.Writer) int` with `"."`, `os.Getenv` and `os.Stderr`.

## Limits to hold to

- A test is a function `Test…` that Go runs as one, so `TestMain` isn't. It is named by its file and its function, as in
  `internal/greet/greet_test.go: TestGreet`. One that moved to another file of its package isn't new.
- The code from before is the files of the commit before, with the pull request's test files in place of the old ones: each
  `_test.go` file and what is in a folder `testdata`. A test file that the pull request deletes is gone there too. Every other
  file stays old, also one that isn't Go.
- A repository can hold several Go modules, as loom does with `build/`. A test runs in the module that its folder belongs to.
- Go builds the tests of a package together, so one that doesn't compile stops all of them. The others still have to run.
  Tried on 2026-12-25 with Go 1.27: `go test -vet=off -gcflags=-e` gives every error with its file and line. With the
  functions that hold the errors taken out, and the imports that nothing uses then turned into `_`, the rest compiles after a
  few rounds. A helper that is taken out takes the tests that use it along.
- The minute that a test gets doesn't count the time to build it.
- A test counts as changed when the text of its function is. A case that is added to a list outside the function isn't seen.
- The checkout stays as it was. The old code is put in a temporary folder outside it, which is removed at the end.
- The command makes no request to GitHub and needs no token. It runs the pull request's own code, so it is only for a job
  without a secret and without a token that can write.
- The log names each new test and how it went, and none of what the tests printed.
- No new Go module in `go.mod`.

## Impact

- New: `cmd/new-tests`, `internal/newtests` with the test that runs this spec (`specrun.Test`, which is given the name of this
  change), and a part in `docs/usage.md`. Where the repository has one package for the definitions of all sentences by then
  (the open change `one-definition-per-sentence`), the definitions and that test go there.
- Before the build, by hand, since no agent can write there: the sentences above go in `openspec/specs/glossary.md`. Their
  definitions are to be there before the build too, by the rule in `openspec/config.yaml`. One that isn't is written in
  the build, and does what is said above.
- After the build, by hand: the lines in `.github/workflows/ci.yaml` that start the command, in a job whose checkout has
  `fetch-depth: 2`. Until then nothing starts it. `FACTORY.md` then names the command too.
- Tests make small repositories in a temporary folder and run the real `git` and `go` there. They need no network, since those
  repositories use nothing but Go's standard library.
- Not here: small deliberate faults in the new code ([loom#172](https://github.com/tunnel49/loom/issues/172)), and tests that
  aren't in Go.
