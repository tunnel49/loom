# Tasks

## 1. The tests

- [ ] 1.1 No test names one of the eleven scenarios, or the spec for it, in its comment any more. The comment still says what the test checks, and
  starts with `// Case:`, as those of other tests without a scenario do
- [ ] 1.2 The comment of `TestImplementPolicy` in `internal/act` names the requirement of the spec `implement-step` by its new name
- [ ] 1.3 `go test ./...`, `go vet ./...` and `gofmt -l .` find nothing wrong, and no test is gone

## 2. Documentation

- [ ] 2.1 `docs/dropped-scenarios.md` says in a sentence or two what it lists and why these scenarios went, and holds the proposal's table word for
  word, with the spec that each was in and where the tests are
- [ ] 2.2 `docs/sandbox.md` links that page where it describes the agent's image
