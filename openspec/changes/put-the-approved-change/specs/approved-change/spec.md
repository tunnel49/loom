## Purpose

How the change that was approved with a Task gets into the specifications: what a Step's agent finds and is told of it, and what
the pull request brings.

## ADDED Requirements

### Requirement: The approved change is in place before the agent starts
When a Step's signed copy has a change, the job `prepare` SHALL put it with `dialekt put` into the files of the commit on `main` that
the Step's commit is, or that its pull request left `main` at. The agent SHALL find `dialekt/` as it is then, and all else as the Step's
commit has it. For a pull request, that goes for each `README.md` in `dialekt/` too. A review of a commit on `main` SHALL get that commit as it is. For a copy without a change,
nothing SHALL be put in.

#### Scenario: A new build
- **WHEN** the Step `implement` runs for an approved dialekt Task whose change adds a scenario to a feature file in `dialekt/spec/` and gives `dialekt/dsl/count.yaml` whole, once in the sandbox `rust` and once in none
- **THEN** its agent finds both files exactly as `dialekt put` writes them into the Step's commit, and every other file as the commit has it

#### Scenario: A change that takes a file away
- **WHEN** the Step `implement` runs for an approved change that takes `dialekt/dsl/old.yaml` away, which the Step's commit has
- **THEN** its agent doesn't find that file, and it is gone in the pull request

#### Scenario: The pull request has the change already
- **WHEN** the Step `fix` and each reviewer that loom has run for the newest commit of a pull request that has the approved change, while `main` has moved on
- **THEN** each agent finds `dialekt/` as that commit has it, with the change in it once, and the commit that `fix` pushes changes nothing there

#### Scenario: The Task was approved again
- **WHEN** a pull request has the change of an earlier approval, the Task was approved again with another change, and the Step `fix` runs
- **THEN** its agent finds `dialekt/` as `dialekt put` writes the newest change into the files of the commit where the pull request left `main`, with nothing that only the earlier change had, and the commit that `fix` pushes has it so

#### Scenario: A README that the change gives
- **WHEN** the Step `implement` runs for an approved change that gives `dialekt/spec/rooms/README.md` and takes `dialekt/spec/halls/README.md` away
- **THEN** its agent finds the first as the change gives it and doesn't find the second, and the pull request has both so

#### Scenario: A README that the build wrote
- **WHEN** the agent of `implement` wrote `dialekt/spec/rooms/README.md` for an area that the change brings, and the Step `fix` runs for that pull request
- **THEN** its agent finds that file as the pull request has it, and the commit that `fix` pushes still has it

#### Scenario: A review of a commit on main
- **WHEN** a reviewer runs for a commit on `main` that has the approved change
- **THEN** its agent finds the commit's files as they are, and the change isn't put in

#### Scenario: A copy without a change
- **WHEN** the Steps `implement`, `fix` and `review` run for an approved dialekt Task whose copy has no change
- **THEN** `dialekt put` isn't started, and each agent finds the files of `dialekt/` as the commit has them

#### Scenario: A Task that needs no signature
- **WHEN** the Steps `implement`, `fix` and `review` run for a Task in loom-e2e, whose catalogue says that its Tasks need no signature
- **THEN** `dialekt put` isn't started, and what each agent is told and the pull request brings is what it would be without this spec

### Requirement: A change that can't be put in stops the Step
When `dialekt put` refuses the approved change, or the job `prepare` is given no program that puts it in, the job SHALL fail before the
agent starts and upload nothing. The run's page SHALL have dialekt's own message, and no line of it SHALL act as a workflow command.

#### Scenario: A change that doesn't fit
- **WHEN** the Step `implement` runs for an approved change that replaces a scenario that the specifications don't have, and `dialekt put` refuses it with a message of two lines, one of which is a workflow command
- **THEN** the job `prepare` fails, its error on the run's page holds both lines, the command doesn't act, nothing is uploaded, and no agent starts

#### Scenario: No program
- **WHEN** the signed copy has a change, and the job `prepare` is given no program that puts it in
- **THEN** the job fails and says so, and nothing is uploaded

### Requirement: The agent can't change what was approved
The agents of the Steps `implement` and `fix` SHALL be able to read, and not change, every file in `dialekt/` in each sandbox, except that they can
add and change a `README.md` there. A patch that changes one of them all the same SHALL be rejected whole, as one that changes a file
outside the policy is.

#### Scenario: The agent edits the specifications
- **WHEN** the agent of `implement` or `fix`, in the sandbox `rust` or in none, tries to change a feature file in `dialekt/spec/`, to delete it, and to add another one beside it
- **THEN** all three are refused, and the patch holds none of them

#### Scenario: The agent writes about an area
- **WHEN** the approved change brings `dialekt/spec/rooms/rooms.feature`, and the agent of `implement`, in the sandbox `rust` or in none, adds `dialekt/spec/rooms/README.md`, adds a line to `dialekt/spec/README.md` and tries to change `dialekt/dsl/rooms.yaml`
- **THEN** the last is refused, and the pull request has both README files beside the change

#### Scenario: A patch that changes them all the same
- **WHEN** the act job hands back a patch that changes a file under `crates/` or `internal/`, a feature file in `dialekt/spec/` and `dialekt/dsl/count.yaml`
- **THEN** the job `finalize` fails, nothing is pushed, and the run's page names the last two files and not the first

### Requirement: The pull request brings the approved change
When the patch of `implement` or `fix` has passed, the job `finalize` SHALL push, as one commit, that patch and the files as `dialekt put`
writes them in `finalize` itself, with the patch's `README.md` files over those. It SHALL put in the change that `prepare` of the same run
put in, in the same place. When it isn't given that change, or `dialekt put` refuses it, the job SHALL fail and push nothing.

#### Scenario: The change and the code
- **WHEN** the agent of `implement` has changed a file under `crates/`, or in no sandbox under `internal/`, for a Task with an approved change
- **THEN** the pull request has one commit, which holds that file and the files of the change exactly as `dialekt put` writes them, and nothing else

#### Scenario: Approved again while the Step runs
- **WHEN** the Task is approved again with another change after the job `prepare` of `implement` or `fix` has ended
- **THEN** the commit that is pushed has the change that the agent found, and nothing of the newer one

#### Scenario: Not the change that prepare put in
- **WHEN** the job `prepare` of `implement` or `fix` put a change in, and the change that reaches `finalize` has another SHA-256 than the one `prepare` gave, or one of the two doesn't reach it
- **THEN** the job `finalize` fails, the run's page says so, and nothing is pushed

#### Scenario: The agent built nothing
- **WHEN** the agent of `implement` changes no file, for a Task with an approved change
- **THEN** the job `finalize` fails and says that the patch changes nothing, and no pull request is opened for the change alone

#### Scenario: A fix that needs no code
- **WHEN** the Task was approved again with another change, and the agent of `fix` finds that the code fits it and changes no file
- **THEN** the commit that is pushed to the pull request holds the files of the newest change and nothing else

### Requirement: The agent is told that the change is in place
An agent that finds the approved change in place SHALL be told so, and that it has nothing to copy. When its pull request's commit didn't
have the change as it was last approved, it SHALL be told that too. Any other agent SHALL be told neither.

#### Scenario: Nothing to copy
- **WHEN** the Step `implement` runs for a Task with an approved change, or `fix` or a reviewer for a pull request that has it
- **THEN** the agent is told the change word for word, and after it "This change is in the specifications already: the files that you find have it. You have nothing to copy."

#### Scenario: The commit had another change
- **WHEN** the Step `fix` or a reviewer runs for a pull request with the change of an earlier approval, and the Task was approved again with another change
- **THEN** the agent is told after those sentences "The pull request's newest commit didn't have it as it was approved last, so what was built there may not fit it."

#### Scenario: Nothing is in place
- **WHEN** a Step runs for a Task whose copy has no change, or a reviewer for a commit on `main`
- **THEN** the agent is told none of these sentences, and the first is told that the Task changes no specification
