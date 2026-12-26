# Tasks

- [ ] 1.1 Scenario "A new test that passes beside one that fails", also when a third new test panics on the old code, and when one doesn't end there, without a test that waits a minute
- [ ] 1.2 Scenario "Every new test fails without the change", with the log naming the new test and how it went
- [ ] 1.3 Case: a test that moved to another file of its package isn't new, and the old file is gone from the old code
- [ ] 1.4 Case: the checked-out commit merges the pull request into `main`, and a test that only `main` got isn't new
- [ ] 1.5 Case: a new test that reads a new file in `testdata` finds it on the old code
- [ ] 1.6 Scenario "A module in a subfolder"
- [ ] 2.1 Scenario "A test of a new function"
- [ ] 2.2 Case: a test whose helper uses a new function doesn't compile, and one that needs neither still runs
- [ ] 2.3 Scenario "A test that skips itself"
- [ ] 3.1 Scenario "A fix with no test", also with the titles `fix: say hello` and `fix!: say hello`
- [ ] 3.2 Scenario "A fix that adds a case to a test", also when a new test fails without the fix instead
- [ ] 3.3 Scenario "A fix whose test doesn't compile without it"
- [ ] 3.4 Scenario "A fix that changes no Go file"
- [ ] 3.5 Case: without a title, nothing is said about a fix
- [ ] 4.1 Scenario "A commit with nothing before it", also for a checkout that holds only the newest of several commits
- [ ] 4.2 Case: `go` can't be started, and the check fails with the reason
- [ ] 4.3 Case: the checkout has the same files after the command as before it
- [ ] 5.1 `docs/usage.md` says, where it describes a repository's own ci, what the command reports, how a job starts it and what that job must not hold, with a link to `openspec/specs/new-tests/spec.md`
