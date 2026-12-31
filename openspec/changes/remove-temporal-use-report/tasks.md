# Tasks

## 1. The report (spec temporal-use)

- [ ] 1.1 `build/cmd/use/` is gone, `build/use.go` holds only `dial`, and `build/use_test.go` holds only what the proposal says stays
- [ ] 1.2 `ReportUse`, `cmd/use`, `TEMPORAL_PRICE` and `TEMPORAL_CREDIT` (also as the start of `TEMPORAL_CREDIT_ENDS`) are found nowhere
  outside `openspec/changes/` and `.github/`
- [ ] 1.3 `go test ./...` and `go vet ./...` pass in `build/`, and the tests that need Temporal's local server ran and weren't skipped

## 2. Documentation

- [ ] 2.1 `docs/factory-loop.md` no longer says that the job of `build.yaml` shows what Temporal billed
