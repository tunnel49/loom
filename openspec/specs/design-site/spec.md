# design-site Specification

## Purpose

Says how the page that reads a proposed change's design aloud gets onto a public site, and how it stays there.

## Requirements

### Requirement: A design's page has an address that is known in advance
The page of a design SHALL be on the site of `tunnel49/starling` under `<repository>-<issue>.html`, with the name of the
Task's repository in tunnel49 and the Task's number. Anyone SHALL be able to open it there without signing in. The page
SHALL be the one that loom's `design-page` makes, with a link to the change's pull request. No recording SHALL take a
commit or a pull request.

#### Scenario: A proposed change is recorded
- **WHEN** a recording is asked for with the repository `loom`, the issue 652, its pull request, a commit and the change `publish-the-recording`
- **THEN** `loom-652.html` on the site plays the design that the change has at that commit, and links to that pull request
- **AND** no repository has a new commit or pull request

### Requirement: A page stays until its design is recorded again
A new recording for the same repository and issue SHALL replace the page, also when the two were asked for shortly after
each other: the one that was asked for last stays. When a recording fails, the run SHALL fail with the message of what
failed, and the page SHALL stay as it was.

#### Scenario: A design that is written again
- **WHEN** a design has a page, and a recording is asked for with a newer commit of it
- **THEN** the page at the same address plays the newer design

#### Scenario: A design that can't be recorded
- **WHEN** a design has a page, and a recording is asked for with a commit whose design has no summary
- **THEN** the run fails and says that the summary is missing, and the page still plays the earlier design

### Requirement: The site's other pages stay
Each publishing of the site SHALL hold every page that was recorded before, whatever started it.

#### Scenario: A second design
- **WHEN** the site has the page of one design, and another design is recorded
- **THEN** both pages open

#### Scenario: The site is published for another reason
- **WHEN** a file in the repository's `site` folder changes on `main`
- **THEN** the site has that file as it is now, and every page that was recorded

#### Scenario: Several recordings at once
- **WHEN** three recordings for three issues end at the same time
- **THEN** all three pages are on the site after the last run

### Requirement: Another workflow asks for a recording
A recording SHALL start only from a `repository_dispatch` of the type `record-a-design`; there SHALL be no form for it. A
message whose repository isn't a plain name, whose issue or pull request isn't a number, whose commit isn't a full SHA or
whose change isn't the name of a change's folder SHALL be refused before anything is fetched.

#### Scenario: A message that names another place
- **WHEN** a message gives `../other` as its repository, or `../../README` as its change
- **THEN** the run fails, says which part is wrong, and neither fetches nor publishes anything

#### Scenario: The workflow itself is changed
- **WHEN** a pull request in `tunnel49/starling` changes the workflow
- **THEN** a run makes the page of a design that is already on loom's `main`, and publishes nothing

### Requirement: What reads a design has no rights
The job that reads a design and makes its page SHALL have a token without any right, and no secret. A design is written by
an agent and recorded before anyone has read it. Only the job that publishes SHALL be able to write, and it SHALL take
nothing from the design but the finished page.

#### Scenario: The two jobs
- **WHEN** a design is recorded
- **THEN** the job that makes the page runs with `permissions: {}`, and the job that publishes neither reads the design nor runs a program on it

### Requirement: The programs are the ones that were checked
The speech program and its voice model SHALL be used only when they have the checksums that the workflow names.

#### Scenario: Another file at the same address
- **WHEN** the downloaded model has another checksum
- **THEN** the run fails before the model is used
