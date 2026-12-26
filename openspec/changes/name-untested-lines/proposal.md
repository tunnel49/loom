## Why

ci runs the Go tests and says only whether they pass. When a pull request changes a line that no test runs, nobody is
told, and whoever reviews it would have to work that out by hand. Measured on `main` on 2026-12-23, with the tests that
need gVisor skipped, the tests reached 84% of loom's statements, so about one in six could change without any test
running it.

Task: [loom#502](https://github.com/tunnel49/loom/issues/502), part of
[loom#172](https://github.com/tunnel49/loom/issues/172).

## What Changes

A new Go command in loom reads what `go test -coverprofile` wrote and the diff of a pull request. It writes the changed
lines that no test runs, each with its file and line number, and how many there are.

## Limits to hold to

- The list is information for people. However long it is, the command succeeds.
- It uses Go's standard library only. `golang.org/x/tools/cover` isn't in `vendor/`, and can't be added in the sandbox.
- It reads files and writes the list. It runs neither the tests nor git, and calls nothing outside.
- It prints paths, numbers and its own errors, and never a line's text.
- It measures one Go module per run. `build/` is a module of its own and gets a run of its own.

## Capabilities

### New Capabilities

- `untested-lines`: adds "The changed lines that no test runs are listed", "A line counts as run when any test runs it",
  "The list is about one module" and "Only unreadable input makes the command fail".

### Modified Capabilities

None.

## Impact

- A new folder in `cmd/` and one in `internal/`, as the other commands have. No new dependency, and no page in `docs/`
  becomes wrong.
- Nothing starts the command yet. ci does with [loom#506](https://github.com/tunnel49/loom/issues/506), which also makes
  the profile and the diff and decides where the list is shown.
- The command takes one profile or several, because ci runs the tests of loom's main module in two jobs, `internal/act`
  in one and all other packages in the other. Each job's profile alone would call lines untested that the other job tests.
- A changed Go file that isn't in the profile adds nothing to the list. Test files, files without statements and files
  left out by a build constraint are such files.

What Go 1.27.5 writes, tried with `-coverpkg=./...`, which counts a line that a test of another package runs:

- The first line is `mode: set`, `mode: count` or `mode: atomic`. Each other line is one block of code, such as
  `github.com/tunnel49/loom/internal/findings/findings.go:12.2,14.1 2 0`: the file by its import path, the start as line
  and column, the end likewise, the number of statements, and how often they ran.
- The same block comes once for each package whose tests ran, with a count of its own. Most of those counts are 0 also
  for a block that is tested.
- The end isn't part of the block. One that ends at `14.1` has nothing on line 14, which is often `}` or `} else {`.
- A block can have 0 statements, as an empty function has. There is nothing to run in it.
- Function signatures, `case` lines, the `}` that ends a body, and blank lines and comments between statements are in no
  block. A comment inside a statement that spans several lines is in that statement's block, and is listed with it.
- Packages without tests are in the profile too, with the count 0.

The diff is what `git diff` writes from the pull request's base to the commit that was tested, with git's usual `a/` and
`b/` before the paths, which start at the repository's root. Its new side has the line numbers that the profile has. In a
hunk, an added line whose own text starts with `++ ` looks like the header of a file, as in a test that holds a diff as
raw text. The hunk's own line counts tell the two apart.
