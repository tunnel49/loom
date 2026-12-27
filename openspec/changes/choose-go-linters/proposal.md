## Why

ci runs `go vet` on loom's Go code and no other linter. An error that the code drops, a function that has grown past what
one can follow, and a test that reaches into the package it tests all pass today, unless whoever reviews the change sees
them. There is something to find: tried on `main` in the last week of 2026, the list below found functions over its limit
for complexity, calls that Temporal's library has replaced, comparisons that miss a wrapped error, and fields of a test
that nothing reads.

A list of linters can also be too long. With every linter that golangci-lint has, it finds several thousand things in the
same code, nearly all of them taste. So the list has to be chosen, and kept with its reasons.

Task: [loom#503](https://github.com/tunnel49/loom/issues/503), part of
[loom#172](https://github.com/tunnel49/loom/issues/172).

## What Changes

A new file, `config/golangci.yaml`, holds the linters for loom's Go code, each choice with its reason beside it. Tests show
on small modules what they find and what they let pass. loom's own code stays as it is.

What the linters find in loom's own code is dealt with in the pull request that starts them in ci,
[loom#506](https://github.com/tunnel49/loom/issues/506). ci's log names the findings there, as they are on that day. A list
written down here would be out of date before the build: it had 15 findings on 2026-12-25 and 27 two days later. Most are
fixed there. A function that is too complex is exempted on its line, with a reason that says what makes it long, since
rewriting it would be a change of its own.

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

## Limits to hold to

- `config/golangci.yaml` is the file above, word for word.
- No Go code of loom changes but for the new test. Nothing that the linters find in it is fixed or exempted here.
- A test runs `golangci-lint` from the `PATH` on small modules that it writes in a temporary folder, and skips itself
  where the program is missing, as the tests that need Podman do. It is missing in the sandbox, so the pull request says
  that this test hasn't run there.

## Capabilities

### New Capabilities

- `go-linters`: adds "The linters find what a review would have to look for" and "An exemption names its linter and its
  reason".

### Modified Capabilities

None.

## Impact

- Nothing starts golangci-lint yet. ci does with [loom#506](https://github.com/tunnel49/loom/issues/506), by hand, which
  also pins its version. It can check all of the code each time, in about ten seconds, and needs no comparison with
  `main`. Checking only the changed lines would miss an old function that grows, because golangci-lint reports it at its
  first line, which didn't change.
- Before the pull request is marked ready, somebody runs the test with golangci-lint 2.16.0.
- FACTORY.md gets the command once ci runs it.
- [tackler#115](https://github.com/tunnel49/tackler/issues/115) asks for the same in tackler. The same list finds 76
  things there on 2026-12-25, a third of them error messages that begin with a capital letter, so that is a change of its own.

Tried and left out, with what they found in the main module on 2026-12-25:

- `gosec` (security), 221: nearly all are files opened, written or run by a name from a variable, which is what loom is
  for.
- `goconst` (repeated text), 291: mostly the words of tests and of GitHub's answers.
- `dupl` (duplicates), none, and one pair of tests in `build/`.
- `nilerr` (an error found and not returned), three with `build/`: each time the error is told in another way on purpose.
- `unparam` (a parameter that always gets the same value), four with `build/`: only helpers of tests.
