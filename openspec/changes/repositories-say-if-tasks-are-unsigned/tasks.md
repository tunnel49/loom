# Tasks

All scenarios are those of the spec `signed-builds`. Tests read catalogues from a stand-in for GitHub, never from GitHub itself.

## 1. What the catalogue says

- [ ] 1.1 Scenario "The label allows it", for a flow and for a Step
- [ ] 1.2 Scenario "The label has another value"
- [ ] 1.3 Scenario "There is no label"
- [ ] 1.4 Scenario "There is no catalogue"
- [ ] 1.5 Scenario "The catalogue of another repository"
- [ ] 1.6 Scenario "The commit has another catalogue than main"
- [ ] 1.7 Scenario "The label is taken back"

## 2. What the run says

- [ ] 2.1 Scenario "Each reason", with the words of the proposal, for a flow and for a Step
- [ ] 2.2 Scenario "The Task is approved"
- [ ] 2.3 Scenario "Unreadable, and the Task is approved", for a refusal, no answer in time, and a file that isn't valid YAML
- [ ] 2.4 Scenario "Unreadable, and nobody approved the Task"

## 3. What stays

- [ ] 3.1 Scenario "A Step that needs no signature", now without reading a catalogue
- [ ] 3.2 Scenarios "The Task was edited since" and "No copy where none is needed", in both jobs
- [ ] 3.3 The other scenarios of `signed-builds` still hold, with dialekt's Tasks needing a signature because its catalogue has no label

## 4. The list

- [ ] 4.1 `config/unsigned-repositories.yaml`, the code that reads it and its tests are gone, and neither code nor config names the repositories in its place

## 5. Documentation

- [ ] 5.1 `docs/design.md`, `docs/factory-loop.md` and `docs/sandbox.md` say, where they name the list today, how a repository says that its Tasks need no
  signed approval, that its `main` is what counts, and that everything else needs the approval. `docs/factory-loop.md` also says how to take it back, and
  that the page names the reason
