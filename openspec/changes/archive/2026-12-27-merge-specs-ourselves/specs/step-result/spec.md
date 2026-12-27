## REMOVED Requirements

### Requirement: The pull request archives the change it builds
**Reason**: Finalize no longer runs OpenSpec, so there is no version of it to keep the same as ci's.
**Migration**: "A built change is merged into the specs and archived" and "The merge changes only what the change names" take
its place.

### Requirement: A change that can't be archived stays
**Reason**: There is no package or container left that can fail to run, and finalize says itself what it refuses.
**Migration**: "A change that doesn't fit its specs is refused" and "A change that isn't archived stays" take its place.

## ADDED Requirements

### Requirement: A built change is merged into the specs and archived
When a step built the OpenSpec change that its issue names, and every task in its `tasks.md` is ticked, the commit that
finalize pushes SHALL also hold the change merged into the specs, and its folder moved to `openspec/changes/archive/`, with
the day in UTC before its name. Finalize SHALL fetch and run no package for that, and no agent SHALL take part. A change that
the commit already holds in the archive SHALL stay as it is.

#### Scenario: A change that is done
- **WHEN** the step `implement` ran on 2026-12-25 on issue 7 of loom-e2e, which names the change `count-words` that adds a requirement, and its patch ticks the change's last open tasks
- **THEN** the pushed commit holds the patch's changes, the requirement in the spec under `openspec/specs/`, and every file of the change, with its ticks, under `openspec/changes/archive/2026-12-25-count-words/` and no longer beside the archive

#### Scenario: The step built no change
- **WHEN** the step's issue names no change, or the step is `propose`
- **THEN** the pushed commit holds the patch's changes alone

#### Scenario: Nothing to fetch or run
- **WHEN** a change is done, and the finalize job's machine has no npm, no Podman and no Docker
- **THEN** the pushed commit holds the change merged and archived all the same

### Requirement: The merge changes only what the change names
In a spec, a requirement that the change adds SHALL come after the others, one that it modifies SHALL be replaced whole where it
stands, one that it removes SHALL be gone, and one that it renames SHALL keep its place. Every other line SHALL stay as it was. A
spec that isn't there yet SHALL be made from the change, with its Purpose. A heading in a code block SHALL count as text.

#### Scenario: Added, modified and removed
- **WHEN** a spec has the requirements `One`, `Two` and `Three`, and the change adds `Four`, modifies `Two` and removes `One`
- **THEN** the spec has `Two` with the change's text, `Three` as it was and `Four`, in that order, and its title and Purpose are as they were

#### Scenario: A renamed requirement
- **WHEN** a spec has the requirements `One` and `Two`, and the change renames `One` to `First`
- **THEN** the spec has `First`, with the text that `One` had, before `Two`

#### Scenario: Renamed and modified
- **WHEN** the change renames `One` to `First` and modifies `First`
- **THEN** the spec has `First` with the change's text, in the place of `One`

#### Scenario: A new spec
- **WHEN** the change `count-words` has a Purpose and two added requirements for the spec `count`, which isn't there yet
- **THEN** `openspec/specs/count/spec.md` has the title `# count Specification`, the change's text under `## Purpose`, and the two requirements under `## Requirements`

#### Scenario: A heading in a code block
- **WHEN** a requirement that the change modifies has a code block, in the spec and in the change, with the line `### Requirement: Example`
- **THEN** the requirement is replaced whole, code block included, and the spec has no other requirement than before

### Requirement: A change that doesn't fit its specs is refused
Finalize SHALL refuse a change that modifies, removes or renames a requirement its spec lacks, adds or renames one to a name
the spec has, modifies one, renamed or not, and leaves out one of its scenarios, or removes a spec's last requirement. It
SHALL also refuse a part it can't read as a change, a new spec without a Purpose, and a change whose folder in the archive is
taken. It SHALL say why, naming the spec, requirement and scenario it is about.

#### Scenario: A requirement that the spec doesn't have
- **WHEN** a change modifies, removes or renames the requirement `Missing`, which the spec `count` doesn't have
- **THEN** it isn't archived, and the reason names `count` and `Missing`

#### Scenario: A name that is taken
- **WHEN** a change adds the requirement `One`, or renames `Two` to `One`, and the spec `count` has `One` already
- **THEN** it isn't archived, and the reason names `count` and `One`

#### Scenario: A scenario is left out
- **WHEN** the requirement `One` has the scenarios `Empty` and `Long`, and the change modifies it with `Empty` alone
- **THEN** it isn't archived, and the reason names `count`, `One` and `Long`

#### Scenario: A part that says nothing to merge
- **WHEN** a change's part for the spec `count` has its requirement under `## NEW Requirements`, or has no requirement at all
- **THEN** it isn't archived, and the reason names `count`

#### Scenario: A line that can't be read
- **WHEN** a change's part for the spec `count` adds a requirement, and also has the line ``- FROM: `Two` `` under `## RENAMED Requirements`, or the heading `### Requirements: Four`
- **THEN** it isn't archived, and the reason names `count` and holds that line

#### Scenario: The same requirement twice
- **WHEN** a change removes the requirement `One` and adds another `One`, or modifies `Two` twice
- **THEN** it isn't archived, and the reason names `count` and that requirement

#### Scenario: A new spec without a Purpose
- **WHEN** a change adds a requirement to the spec `count`, which isn't there yet, and has no Purpose for it
- **THEN** it isn't archived, and the reason names `count` and says that its Purpose is missing

#### Scenario: The last requirement is removed
- **WHEN** the spec `count` has the requirement `One` alone, and the change removes it and adds none
- **THEN** it isn't archived, and the reason names `count` and `One`

#### Scenario: Archived twice on one day
- **WHEN** the change `count-words` is done on 2026-12-25, and the archive holds `2026-12-25-count-words` already
- **THEN** it isn't archived, the archive stays as it was, and the reason names that folder

### Requirement: A change that isn't archived stays
When a task of the change isn't ticked, or finalize refuses the change, the pushed commit SHALL hold the patch's changes
alone. The pull request SHALL be opened all the same. Its description and the run page SHALL say that the change isn't
archived and why, with each task that isn't ticked or the reason for the refusal, as text that links and closes nothing.

#### Scenario: A task that isn't ticked
- **WHEN** the agent ticked two of the change's three tasks
- **THEN** the pull request is opened without archiving the change, and its description and the run page hold the third task

#### Scenario: One of two specs doesn't fit
- **WHEN** every task is ticked, and the change fits one of its two specs and modifies a requirement that the other doesn't have
- **THEN** the pull request is opened without archiving the change, no file under `openspec/` differs but the task list, and its description and the run page hold the reason
