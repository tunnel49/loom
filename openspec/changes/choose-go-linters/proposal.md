## Why

ci runs `go vet` on loom's Go code and no other linter. An error that the code drops, a function that has grown past what
one can follow, and a test that reaches into the package it tests all pass today, unless whoever reviews the change sees
them. Tried on `main` on 2026-12-25, golangci-lint with the list below finds 15 things in loom's two modules. Among them
are six functions over its limit for complexity, four calls that Temporal's library has replaced, two comparisons that
miss a wrapped error, and two fields of a test that nothing reads.

A list of linters can also be too long. With every linter that golangci-lint has, it finds several thousand things in the
same code, nearly all of them taste. So the list has to be chosen, and kept with its reasons.

Task: [loom#503](https://github.com/tunnel49/loom/issues/503), part of
[loom#172](https://github.com/tunnel49/loom/issues/172).

## What Changes

A new file, `config/golangci.yaml`, holds the linters for loom's Go code, each choice with its reason beside it. The 15
things that they find today are fixed, or exempted in the code with a reason, so that from then on every finding is new.

This is the whole file. It was tried with golangci-lint 2.16.0, which accepts it:

```yaml
# The linters for loom's Go code, run by golangci-lint 2.16.0. Beside each choice against golangci-lint's own is its reason.
version: "2"
run:
  # Findings name files from the folder that the linter runs in, not from this one.
  relative-path-mode: wd
linters:
  default: standard
  enable:
    # A function gets hard to follow, for a person and for an agent, before it breaks a test.
    - gocognit
    # A comparison with == or a type assertion misses an error that somebody wrapped on the way.
    - errorlint
    # Tests use the package from outside, as its callers do.
    - testpackage
    # An exemption says which linter it silences, and why.
    - nolintlint
  settings:
    errorlint:
      # Whether an error is wrapped (%w) or only told (%v) is a choice about what callers may rely on.
      errorf: false
    gocognit:
      # golangci-lint's own limit. gocognit counts nesting, so a long list of simple steps stays under it.
      min-complexity: 30
    nolintlint:
      require-explanation: true
      require-specific: true
    staticcheck:
      # staticcheck's own choice, without its suggestions on style (QF), which change nothing that matters.
      checks: ["all", "-QF*", "-ST1000", "-ST1003", "-ST1016", "-ST1020", "-ST1021", "-ST1022"]
    testpackage:
      # The one file that opens a package's inside to its tests. golangci-lint would allow internal_test.go too.
      skip-regexp: (^|/)export_test\.go$
  exclusions:
    presets:
      # The unchecked error of a Close, a print or a removal: there is nothing to do about it.
      - std-error-handling
    rules:
      # Tests hold fake servers: long lists of answers, and writes whose failure shows as a failed test.
      - path: (_test\.go$|test/[^/]+\.go$)
        linters: [errcheck, gocognit]
issues:
  # Every finding is shown. By default the same one is shown three times at most.
  max-issues-per-linter: 0
  max-same-issues: 0
```

What it finds on `main` today, and what is to be done about it:

- `internal/definition/definition.go` and `internal/workspace/workspace.go` compare an error with `io.EOF` by `!=` and
  `==`: use `errors.Is`.
- `internal/patch/patch_test.go` sets `b` from the first `strings.Cut` and never reads that value: leave it out.
- `build/lock_test.go` and `build/task_test.go`: the fields `ended` and `pullGet` are never used: remove them.
- `build/job.go` calls `DescribeWorkflowExecution` of Temporal's client four times. It is replaced by `DescribeWorkflow`,
  whose answer holds the same response in its field `RawResponse`. The test client `laggingList` in
  `build/lock_test.go` answers the old call, and has to answer the new one.
- Too complex: `run` in `internal/act/act.go` (61), `readTexts` in `internal/prepare/fix.go` (57), `seal` in
  `internal/prepare/main.go` (47), `copyOver` in `internal/runtests/view.go` (37), `FindPhase` in `build/task.go` (37) and
  `Build` in `internal/workspace/workspace.go` (31). Exempt each on the line of its `func`, with
  `//nolint:gocognit // <reason>`. The reason says what makes that function long, in a few words.

## Limits to hold to

- `config/golangci.yaml` is the file above, word for word.
- No behaviour of loom changes, and none of the six functions is rewritten. That would be a change of its own.
- A test runs `golangci-lint` from the `PATH` on small modules that it writes in a temporary folder, and skips itself
  where the program is missing, as the tests that need Podman do. It is missing in the sandbox, so the pull request says
  that this test hasn't run there.
- Anything that golangci-lint would find in code that is newer than the list above can wait for the pull request that
  starts it in ci.

## Capabilities

### New Capabilities

- `go-linters`: adds "The linters find what a review would have to look for", "loom's own code has no finding" and "An
  exemption names its linter and its reason".

### Modified Capabilities

None.

## Impact

- Nothing starts golangci-lint yet. ci does with [loom#506](https://github.com/tunnel49/loom/issues/506), by hand, which
  also pins its version. It can check all of the code each time, in about ten seconds, and needs no comparison with
  `main`. Checking only the changed lines would miss an old function that grows, because golangci-lint reports it at its
  first line, which didn't change.
- Before the pull request is marked ready, somebody runs the test and both modules with golangci-lint 2.16.0.
- FACTORY.md gets the command once ci runs it.
- [tackler#115](https://github.com/tunnel49/tackler/issues/115) asks for the same in tackler. The same list finds 76
  things there, a third of them error messages that begin with a capital letter, so that is a change of its own.

Tried and left out, with what they find in the main module today:

- `gosec` (security), 221: nearly all are files opened, written or run by a name from a variable, which is what loom is
  for.
- `goconst` (repeated text), 291: mostly the words of tests and of GitHub's answers.
- `dupl` (duplicates), none, and one pair of tests in `build/`.
- `nilerr` (an error found and not returned), three with `build/`: each time the error is told in another way on purpose.
- `unparam` (a parameter that always gets the same value), four with `build/`: only helpers of tests.
