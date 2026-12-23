# Tasks

The tests are already on main, in `internal/envelope/retry_test.go`.

## 1. A short Cloud KMS outage (spec step-artifacts)

- [x] 1.1 Scenario "Cloud KMS is unavailable for a moment" (`TestCloudKMSUnavailableForAMoment`)
- [x] 1.2 Scenario "Cloud KMS stays unavailable" (`TestCloudKMSStaysUnavailable`)
- [x] 1.3 Scenario "Cloud KMS refuses a call" (`TestCloudKMSRefusalIsNotRetried`)
- [x] 1.4 Scenario "Cloud KMS never answers" (`TestCloudKMSNeverAnswers`)

## 2. Documentation

- [x] 2.1 `docs/setup.md`: the App of finalize is installed on `loom` too
