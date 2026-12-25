## Purpose

Says what a pull request's run page tells about the tests it adds: which of them pass without the change, and so don't show it.

## ADDED Requirements

### Requirement: A new test that passes without the change is named
For a pull request that changes a Go file, the check SHALL run each test that it adds on the code of the commit before it,
with the pull request's test files, and SHALL list on the run page those that pass there. A test is added when its package
had none of that name. Each SHALL run on its own, and one that hasn't ended after a minute SHALL count as failing. The check
SHALL pass, whatever it lists.

#### Scenario: A new test that passes beside one that fails
- **WHEN** a pull request makes `Greet` answer "hello" where it answered "hi", and adds to `internal/greet/greet_test.go` the tests `TestHello`, which wants "hello", and `TestNotSilent`, which wants any answer
- **THEN** the run page lists `internal/greet/greet_test.go: TestNotSilent` as passing without the change, and not `TestHello`

#### Scenario: Every new test fails without the change
- **WHEN** the same pull request adds only `TestHello`, beside a `TestNotSilent` that was there before
- **THEN** the check adds nothing to the run page

#### Scenario: A module in a subfolder
- **WHEN** the folder `tool/` holds a Go module of its own, and a pull request adds `TestCount` in `tool/count/count_test.go`, which passes on the code that was there
- **THEN** the run page lists `tool/count/count_test.go: TestCount` as passing without the change

### Requirement: A test that says little is listed apart
A new test that doesn't compile on the code of the commit before, or skips itself there, SHALL be listed on the run page apart
from those that pass there, with which of the two it is. A test SHALL count as not compiling only when the test itself, or
something that it uses, doesn't compile there. The package's other new tests SHALL still run.

#### Scenario: A test of a new function
- **WHEN** a pull request adds the function `Wave`, and in one test file `TestWave`, which calls it, and `TestNotSilent`, which only uses what was there and passes
- **THEN** the run page lists `TestNotSilent` as passing without the change, and apart from it `TestWave`, as one that doesn't compile

#### Scenario: A test that skips itself
- **WHEN** a pull request adds `TestLoud`, which skips itself on the code from before
- **THEN** the run page lists `TestLoud` apart from those that pass, as skipped

### Requirement: A fix without a test that fails is named
When the title of a pull request that changes a Go file has the type `fix`, with or without a scope or a `!`, and none of the
tests that it adds or changes fails on the code of the commit before, the run page SHALL say so. A test that doesn't compile
there, or skips itself, SHALL NOT count as failing. The check SHALL pass all the same.

#### Scenario: A fix with no test
- **WHEN** a pull request titled `fix(greet): say hello` changes `internal/greet/greet.go` and no test
- **THEN** the run page says that this fix has no test that fails without it, and the check passes

#### Scenario: A fix that adds a case to a test
- **WHEN** a pull request titled `fix: double negative numbers` adds a negative number to the list of cases in the body of `TestDouble`, and the test fails with it on the code from before
- **THEN** the check adds nothing to the run page

#### Scenario: A fix whose test doesn't compile without it
- **WHEN** a pull request titled `fix: wave too` adds the function `Wave`, and `TestWave` as its only test
- **THEN** the run page lists `TestWave` as one that doesn't compile, and says that this fix has no test that fails without it

#### Scenario: A fix that changes no Go file
- **WHEN** a pull request titled `fix: name the right folder` changes only `scripts/greet.sh`
- **THEN** the check adds nothing to the run page

### Requirement: A check that can't be made fails
When the checkout doesn't hold the commit before the pull request, or the tests can't be run at all, the check SHALL fail and
say why, so that an empty run page is never taken for a good result.

#### Scenario: A commit with nothing before it
- **WHEN** the checked-out commit has no parent in the checkout
- **THEN** the check fails and says that the checkout doesn't hold the commit before the pull request
