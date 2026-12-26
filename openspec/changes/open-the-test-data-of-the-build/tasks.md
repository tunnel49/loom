# Tasks

- [ ] 1.1 Scenario "The agent changes the module's test data"
- [ ] 1.2 Case: the definition opens a file in a folder under `build/testdata/` for change and its policy allows it, while
  `build/go.mod`, `build/go.sum`, `build/vendor/` and other folders in `build/` stay closed for change
- [ ] 1.3 Scenarios "The agent changes the module in build/" and "The agent changes a dependency" still hold
- [ ] 1.4 Scenario "The two definitions" (spec `fix-step`) still holds, with `build/testdata/` open in both
- [ ] 2.1 `docs/sandbox.md` names `build/testdata/` where it says what the step `implement` can change, and where it says
  which patterns open `build/`
