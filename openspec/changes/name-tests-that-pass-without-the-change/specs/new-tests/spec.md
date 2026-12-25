## Purpose

Says what a pull request's run page tells about the tests it adds: which of them pass without the change, and so don't show it.

## ADDED Requirements

### Requirement: A new test that passes without the change is named
For a pull request that changes a Go file, the check SHALL run each test that it adds on the code of the commit before it,
with the pull request's test files, and SHALL list on the run page those that pass there. A test is added when its package
had none of that name. Each SHALL run on its own, and one that hasn't ended after a minute SHALL count as failing. The check
SHALL pass, whatever it lists.

#### Scenario: A new test that passes beside one that fails
- **GIVEN** before the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hi" }
  ```
- **AND** after the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hello" }
  ```
- **AND** after the pull request, the file `internal/greet/greet_test.go` is:
  ```go
  package greet

  import "testing"

  func TestHello(t *testing.T) {
  	if Greet() != "hello" {
  		t.Fatal(Greet())
  	}
  }

  func TestNotSilent(t *testing.T) {
  	if Greet() == "" {
  		t.Fatal("silent")
  	}
  }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page lists as passing without the change:
  ```text
  internal/greet/greet_test.go: TestNotSilent
  ```

#### Scenario: Every new test fails without the change
- **GIVEN** before the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hi" }
  ```
- **AND** before the pull request, the file `internal/greet/greet_test.go` is:
  ```go
  package greet

  import "testing"

  func TestNotSilent(t *testing.T) {
  	if Greet() == "" {
  		t.Fatal("silent")
  	}
  }
  ```
- **AND** after the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hello" }
  ```
- **AND** after the pull request, the file `internal/greet/greet_test.go` is:
  ```go
  package greet

  import "testing"

  func TestNotSilent(t *testing.T) {
  	if Greet() == "" {
  		t.Fatal("silent")
  	}
  }

  func TestHello(t *testing.T) {
  	if Greet() != "hello" {
  		t.Fatal(Greet())
  	}
  }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page stays empty

#### Scenario: A module in a subfolder
- **GIVEN** before the pull request, the file `tool/go.mod` is:
  ```text
  module example.com/tool

  go 1.27
  ```
- **AND** before the pull request, the file `tool/count/count.go` is:
  ```go
  package count

  func Count(s string) int { return len(s) }
  ```
- **AND** after the pull request, the file `tool/count/count_test.go` is:
  ```go
  package count_test

  import (
  	"testing"

  	"example.com/tool/count"
  )

  func TestCount(t *testing.T) {
  	if count.Count("abc") != 3 {
  		t.Fatal("not 3")
  	}
  }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page lists as passing without the change:
  ```text
  tool/count/count_test.go: TestCount
  ```

### Requirement: A test that says little is listed apart
A new test that doesn't compile on the code of the commit before, or skips itself there, SHALL be listed on the run page apart
from those that pass there, with which of the two it is. A test SHALL count as not compiling only when the test itself, or
something that it uses, doesn't compile there. The package's other new tests SHALL still run.

#### Scenario: A test of a new function
- **GIVEN** before the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hi" }
  ```
- **AND** after the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hi" }

  func Wave() string { return "a hand waves" }
  ```
- **AND** after the pull request, the file `internal/greet/greet_test.go` is:
  ```go
  package greet

  import (
  	"strings"
  	"testing"
  )

  func TestWave(t *testing.T) {
  	if !strings.Contains(Wave(), "hand") {
  		t.Fatal(Wave())
  	}
  }

  func TestNotSilent(t *testing.T) {
  	if Greet() == "" {
  		t.Fatal("silent")
  	}
  }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page lists as passing without the change:
  ```text
  internal/greet/greet_test.go: TestNotSilent
  ```
- **AND** the run page lists as saying little:
  ```text
  internal/greet/greet_test.go: TestWave (doesn't compile)
  ```

#### Scenario: A test that skips itself
- **GIVEN** before the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hi" }
  ```
- **AND** after the pull request, the file `internal/greet/greet_test.go` is:
  ```go
  package greet

  import "testing"

  func TestLoud(t *testing.T) {
  	t.Skip("no loudspeaker")
  }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page lists as saying little:
  ```text
  internal/greet/greet_test.go: TestLoud (skipped)
  ```

### Requirement: A fix without a test that fails is named
When the title of a pull request that changes a Go file has the type `fix`, with or without a scope or a `!`, and none of the
tests that it adds or changes fails on the code of the commit before, the run page SHALL say so. A test that doesn't compile
there, or skips itself, SHALL NOT count as failing. The check SHALL pass all the same.

#### Scenario: A fix with no test
- **GIVEN** the pull request has the title `fix(greet): say hello`
- **AND** before the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hi" }
  ```
- **AND** after the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hello" }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page says `This fix has no test that fails without it`

#### Scenario: A fix that adds a case to a test
- **GIVEN** the pull request has the title `fix: double negative numbers`
- **AND** before the pull request, the file `internal/double/double.go` is:
  ```go
  package double

  func Double(n int) int { return max(n, 0) * 2 }
  ```
- **AND** before the pull request, the file `internal/double/double_test.go` is:
  ```go
  package double

  import "testing"

  func TestDouble(t *testing.T) {
  	for n, want := range map[int]int{2: 4} {
  		if got := Double(n); got != want {
  			t.Errorf("Double(%d) is %d", n, got)
  		}
  	}
  }
  ```
- **AND** after the pull request, the file `internal/double/double.go` is:
  ```go
  package double

  func Double(n int) int { return n * 2 }
  ```
- **AND** after the pull request, the file `internal/double/double_test.go` is:
  ```go
  package double

  import "testing"

  func TestDouble(t *testing.T) {
  	for n, want := range map[int]int{2: 4, -2: -4} {
  		if got := Double(n); got != want {
  			t.Errorf("Double(%d) is %d", n, got)
  		}
  	}
  }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page stays empty

#### Scenario: A fix whose test doesn't compile without it
- **GIVEN** the pull request has the title `fix: wave too`
- **AND** before the pull request, the file `internal/greet/greet.go` is:
  ```go
  package greet

  func Greet() string { return "hi" }
  ```
- **AND** after the pull request, the file `internal/greet/wave.go` is:
  ```go
  package greet

  func Wave() string { return "a hand waves" }
  ```
- **AND** after the pull request, the file `internal/greet/wave_test.go` is:
  ```go
  package greet

  import "testing"

  func TestWave(t *testing.T) {
  	if Wave() == "" {
  		t.Fatal("no hand")
  	}
  }
  ```
- **WHEN** the new tests are checked
- **THEN** the run page lists as saying little:
  ```text
  internal/greet/wave_test.go: TestWave (doesn't compile)
  ```
- **AND** the run page says `This fix has no test that fails without it`

#### Scenario: A fix that changes no Go file
- **GIVEN** the pull request has the title `fix: name the right folder`
- **AND** after the pull request, the file `scripts/greet.sh` is:
  ```text
  echo hello
  ```
- **WHEN** the new tests are checked
- **THEN** the run page stays empty

### Requirement: A check that can't be made fails
When the checkout doesn't hold the commit before the pull request, or the tests can't be run at all, the check SHALL fail and
say why, so that an empty run page is never taken for a good result.

#### Scenario: A commit with nothing before it
- **GIVEN** the commit has no parent
- **WHEN** the new tests are checked
- **THEN** the check fails and says `the checkout doesn't hold the commit before the pull request`
