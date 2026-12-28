## Why

ci runs loom's Go tests and says nothing of the code that no test runs. In ten merged pull requests that was 116 new lines, mostly
the handling of errors, and in two of the ten a real fault sat in such a place. In nine others 65 of 1,029 changed lines had no test,
and nearly all of these only pass on an error.

The 116 lines were read one by one. 107 only need a test, most of them with a stand-in that fails. 8 can't be reached, such as the
error of turning plain text into JSON, and there the code can be changed so that the line goes. The last one is a `main` that only
calls `Main`. So nothing needs a way past the check, and an agent would use one if it were there. A percentage doesn't help either:
at 80%, none of the ten pull requests would have been stopped.

Task: [loom#502](https://github.com/tunnel49/loom/issues/502), part of [loom#969](https://github.com/tunnel49/loom/issues/969).

## What Changes

- A new Go command reads the profiles of `go test -coverprofile` and the diff of what a pull request changed. It names each changed
  line that no test runs, and fails when there is one.
- Every changed line of code counts, the handling of errors included. There is no percentage and no exemption. Only a `main` that does
  nothing but call `Main` isn't counted.
- What it writes tells the agent that fixes the pull request which lines need a test. It isn't a list for a person to read.

Nothing starts the command yet. ci does with [loom#506](https://github.com/tunnel49/loom/issues/506), and from then on it holds the merge.

## What it writes

When it fails, word for word but for the lines it names:

```text
internal/tally/clock_windows.go:9 (not measured): return now()
internal/tally/tally.go:14: return 0, fmt.Errorf("tally: %w", err)
2 changed lines are run by no test. Write a test that runs each of them. Where none can, change the code so that the line goes. No line can be exempted.
"Not measured" means that no profile has the line. Look for what keeps it out of the tests' build: a build tag, the folder's name, a go.mod of its own or a //line comment.
```

- The path is the one from the repository's root. The text is the line's own, without the space around it: ci tests a pull request merged
  into `main`, and the agent works on the pull request's own commit, where the line can have another number.
- The last line is there only when a line is marked `(not measured)`. For one line the sentence begins `1 changed line is run by no test.
  Write a test that runs it.`
- The sentences come last because the agent gets only the end of a long log, at most 32 KiB.

When it succeeds: `Tests run every changed line that counts: 12.`, with the number of those lines, which can be 0.

## Limits to hold to

- The command's input is files: the profiles, the diff, and the source of the commit that was tested. It runs neither the tests nor git,
  and asks nothing of the network.
- One run looks at one Go module. It is given the module's folder, any number of profiles, the diff of the whole repository, and the
  folders of the other modules that are measured by themselves. In loom that is one run for the root, told of `build/`, and one for `build/`,
  told of the root. A diff that is empty has no changed line, so the command succeeds.
- There is no list of packages to leave out, no setting and no comment for it, and no file in the repository that the command reads one from.
- It needs no new Go module: the standard library reads Go source (`go/parser`).
- The command's own `main` only calls `Main`.
- Its tests write the small modules they need in a temporary folder. A Go file kept in a `testdata` folder would count as code that no
  test runs.

## What a profile looks like

Tried with Go 1.27.5 and `go test -coverpkg=./... -coverprofile=<file> ./...`:

```text
mode: set
github.com/tunnel49/loom/internal/tally/tally.go:19.3,20.1 1 0
```

- After the first line, each line is a block of code: the file, the line and column where it begins, those where it ends (the end itself is
  outside), its number of statements, and how often it ran. The file begins with the module's path from `go.mod`, not with a folder.
- Each package's tests write all the blocks they were built with, so the same block comes many times, with 0 and with more. It ran when
  one of them says so. The profile of loom's root had 70,000 lines.
- Without `-coverpkg=./...` only a package's own tests count for it, and `internal/findings`, which others test, comes out as 0%.
- A block can begin or end within a line, as in `defer func() { n++ }()`, which has two.
- A block covers no `case` line, and nothing of a statement that follows a function written inside it, such as the last line of a call
  whose first argument is a function. The beginning of a statement is always in a block. Every statement of loom's two modules was looked
  up: only those in a `case` line, such as `case <-ctx.Done():`, had none. So whether a line ran can be told from where its
  statements begin. Code belongs to the innermost statement around it: a line in the body of an `if` to the statement there, not to the `if`.
- A file that isn't built, such as one with `//go:build windows`, isn't in the profile. Neither is one that has only types.
- A function below a comment `//line other.go:100` is in the profile under the name `other.go`, with its real line numbers.

## Capabilities

### New Capabilities

- `untested-lines`: adds "A changed line that no test runs fails the command", "Only the code of a function counts", "A main that only calls
  Main isn't counted", "Nothing in the repository leaves code out", "What the command writes is enough to put it right" and "Input that
  can't be read fails the command".

### Modified Capabilities

None.

## Impact

- New: a folder in `cmd/`, a package in `internal/` and a section in `docs/usage.md`. No code that is there changes.
- **What it doesn't see.** That a test runs a line doesn't mean that it checks anything there. A changed `case` line isn't counted, since a
  profile says nothing of it, but the code below it is. Old code that is moved or indented anew counts as changed, as the diff shows it.
- **Three `main` functions in loom do more than call `Main`:** those of `cmd/finalize` and `cmd/factory-merge` choose by an argument, and that of
  `build/cmd/use` calls `ReportUse`. They stay as they are. Whoever changes a line in one of them first moves what it does into the package.
- **A new Go module** in the repository fails the check for as long as ci doesn't measure it, since the command isn't told of it.

By hand:

- [loom#506](https://github.com/tunnel49/loom/issues/506) starts the command in `.github/workflows/`, which the factory's agent can't change. The
  diff has to be the one between `main` and the commit that the tests ran on. Both jobs that test the root have to measure with
  `-coverpkg=./...` and hand on their profiles. A pull request can change the command too, so ci should start the one from `main`.
- Before that, somebody runs the command on a pull request that was merged with untested lines, and compares.
- The rule that lines are never exempted, and that only a whole package can be left out one day, binds later changes and has no record in
  `docs/decisions/` yet. A person adds it with this proposal.

Not in this change: a list of packages that are left out. It would be for an adapter, a package that only carries messages and decides
nothing, and loom has none yet. The first one brings the list, in a place that the factory's agent can't write to, which `config/` isn't.
Nor is it in this change that an agent hears of these lines before it hands over its work.
