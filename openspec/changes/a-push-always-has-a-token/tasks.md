# Tasks

- [ ] 1.1 Scenario "A push without a token", with the step `implement` and with the step `fix`
- [ ] 1.2 Case: the push in `internal/result`, called without a token, is refused before git is called: for a folder that is no git checkout, the error says that the token is missing and holds nothing of git's
- [ ] 1.3 Scenario "The branch moved" and its case of a fast-forward still hold, with a token that the tests of `internal/result` give
- [ ] 1.4 Scenarios "An issue becomes a pull request" and "A fix on a pull request" still hold, with a stand-in for GitHub that refuses whoever comes without the token
