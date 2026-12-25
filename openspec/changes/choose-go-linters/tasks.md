# Tasks

- [ ] 1.1 `config/golangci.yaml` is there, word for word as in the proposal
- [ ] 1.2 Scenario "An ignored error"
- [ ] 1.3 Scenario "An error that nothing can be done about"
- [ ] 1.4 Scenario "A comparison that misses a wrapped error"
- [ ] 1.5 Scenario "A function that is too complex"
- [ ] 1.6 Scenario "A long fake server in a test", in both places
- [ ] 1.7 Scenario "A test inside the package it tests"
- [ ] 1.8 Scenario "Many findings of one kind"
- [ ] 2.1 Scenario "An exemption with a reason"
- [ ] 2.2 Scenario "An exemption that says too little", both cases
- [ ] 2.3 Scenario "An exemption that nothing needs"
- [ ] 3.1 The findings that the proposal lists are fixed: the two comparisons, the value that is never read, the two unused fields, and the four replaced calls
- [ ] 3.2 The six functions that the proposal names are exempted, each with its reason
- [ ] 3.3 Scenario "Both modules", in a test that skips itself where golangci-lint is missing
- [ ] 3.4 All other tests of both modules pass as before
