# Loom

Loom is an AI factory: a GitHub issue goes in, a reviewed pull request comes out. The Go code here runs
one agent Step in a sandbox, as jobs of a GitHub Actions workflow. Other repos run it from `main`, so a
mistake here reaches all of them.

## Layout

- `cmd/prepare`, `cmd/act` and `cmd/finalize` are the jobs of a Step, in that order. They only call
  `Main` in the package of the same name in `internal/`.
- `internal/definition` reads a Step's definition: the files the agent sees and may change. `internal/result`
  checks its patch against it.
- `cmd/factory-merge` and `internal/factorymerge` merge a Step's pull request without an approval, in the
  repositories on `config/factory-repositories.yaml`.
- `internal/specrun` runs an OpenSpec spec's scenarios as tests.
- `build/` is the Temporal workflow that builds one Change, and the report of what Temporal bills for it. It
  is a Go module of its own, so run the Go commands below in there too when you change it.
- `openspec/specs/` says what all of it does.

## Build and test

`go test ./...`, `go vet ./...` and `gofmt -l .`, `tests/run.sh` for the scripts in `scripts/`, and
`openspec validate --all --strict` for the specs and changes in `openspec/`. Tests that need gVisor or Podman skip
themselves where those are missing.

## Rules for the code

- Tests call the code in-process, never a built binary, and never the real GitHub, Google Cloud or model.
- A test of a scenario names it in the comment above: `// Scenario: <name> (spec <spec>).`
- The job logs are public: nothing secret, and no private data, is printed.
- What checks something is called check or validate, never judge or referee.
