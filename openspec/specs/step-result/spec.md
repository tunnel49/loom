# step-result Specification

## Purpose

Says how an agent step's patch is checked against its definition before anything uses it.

## Requirements

### Requirement: The finalize job checks the step's patch
After the act job, the finalize job SHALL check the patch that job handed back against the step's
definition on loom's `main`, and SHALL list the files the patch changes on the run page. It SHALL fail,
and say why on the run page, when the patch is rejected, changes nothing or can't be decrypted. It
SHALL hold no token that can write to a repository until the patch has passed.

#### Scenario: A patch within the policy
- **WHEN** the act job hands back a patch that changes one file and adds another, both allowed by the step's policy
- **THEN** the check passes, and the run page lists the two files

#### Scenario: A patch that changes nothing
- **WHEN** the act job hands back an empty patch
- **THEN** the finalize job fails, and the run page says that the patch changes nothing

#### Scenario: Cloud KMS refuses to decrypt the patch
- **WHEN** Cloud KMS refuses to decrypt for the finalize job
- **THEN** the job fails, and the run page holds Cloud KMS's own message

#### Scenario: A file named like a workflow command
- **WHEN** the patch adds an allowed file whose name holds a line that is a GitHub workflow command
- **THEN** the run page shows the name, and the command doesn't act

### Requirement: Checked on the applied result, against the step's commit
The patch SHALL be applied to a fresh checkout of the commit the step started from, never to
what the sandbox handed back as its input, and the changed paths and modes of that result SHALL
be what is checked, never the patch's own headers.

#### Scenario: A patch whose headers name another path
- **WHEN** a crafted patch's headers name `internal/a_test.go` but applying it changes `internal/a.go`
- **THEN** the step is checked on `internal/a.go` and rejected by a policy that allows only tests

### Requirement: A fault of git's isn't blamed on the patch
When git can't work on the checkout of the step's commit, whatever the patch, the finalize job SHALL fail
with git's own message on the run page, and SHALL NOT say that the patch is rejected.

#### Scenario: A checkout git can't read
- **WHEN** the finalize job's checkout of the step's commit is one that git can't read
- **THEN** the job fails, and the run page holds git's own message and doesn't say that the patch is rejected

### Requirement: Nothing from the patch is run
Checking and applying the patch SHALL run nothing it contains: no build, hook, filter or script.

#### Scenario: A patch adding a git hook and a filter
- **WHEN** the patch adds `.gitattributes` with a filter and a hooks folder, and the definition names neither
- **THEN** no filter or hook runs, and the patch is rejected

### Requirement: Changes outside the policy are rejected whole
Every added, changed or deleted path SHALL match the policy's `allow` patterns. One that doesn't
SHALL reject the whole patch and fail the step; nothing SHALL be filtered out to keep the rest.

#### Scenario: One file outside the policy
- **WHEN** a patch changes three allowed test files and `internal/run/helper.go`, and the policy allows only tests
- **THEN** the finalize job fails, and the run page names `internal/run/helper.go` and none of the three

#### Scenario: A deleted file
- **WHEN** the agent deletes a readable file in a folder it owns and the policy doesn't allow that path
- **THEN** the step fails

### Requirement: Unsafe entries are rejected
A patch SHALL be rejected when it names `.git` in any path or writes through a link. Symlinks,
submodules and executable bits are checked like any other change, by the policy alone.

#### Scenario: A write through a link
- **WHEN** the step's commit holds a link to a folder and the patch adds a file under it
- **THEN** applying refuses it, nothing is written through the link, and the step fails

#### Scenario: An executable bit
- **WHEN** the patch makes an allowed file and a file outside the policy executable
- **THEN** the step fails naming only the file outside the policy

#### Scenario: A new file under a hidden file's name
- **WHEN** the agent creates a file with the path of a file hidden from it
- **THEN** applying refuses it, the step fails, and its result says the path already exists in the repository

### Requirement: A step on an issue ends in a pull request
When the patch of a step that works on an issue has passed, the finalize job SHALL push it as one commit
on the step's commit to the step's own branch, open a pull request from there to `main`, and link it on the run
page. The pull request SHALL close the issue, unless the step is `propose`. The commit's author SHALL be the App
the job signs in as. The step `fix` SHALL open none, and add to the one it fixes instead. A step that works on no issue
SHALL push nothing.

#### Scenario: An issue becomes a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a branch `implement/7-count-words` with one commit on the step's commit, holding the patch's changes, and a pull request from it to `main` that closes issue 7, linked on the run page

#### Scenario: GitHub refuses the pull request
- **WHEN** GitHub refuses to open the pull request
- **THEN** the job fails, and the run page holds GitHub's own message and names the branch that was pushed

### Requirement: Pushed only to the step's own branch
A valid result SHALL be committed with modes from git and pushed only to the step's own branch, or for the step `fix` to
the branch of the pull request it fixes, as a fast-forward of the step's commit; never to `main`, never forced, never
`.github/workflows/` (the pushing token has no `workflows` permission, which finalize's App manifest sets).

#### Scenario: The branch moved
- **WHEN** the step's branch has a commit the step didn't start from
- **THEN** the push is refused, no pull request is opened and the step fails

### Requirement: The pull request follows the conventions
The pull request's title, its description and the commit message SHALL come from fixed templates, the issue's title and the reason
that the built change's proposal gives, and SHALL follow `docs/conventions.md`. They SHALL hold no text from the agent, but for the
title, the What and the Why that the agents of the steps `propose` and `record` hand back for them, and the names of failing tests and
packages in the commit message.

#### Scenario: The repo's check of the title and description
- **WHEN** loom's check `pr-title` runs on a pull request that finalize opened
- **THEN** it passes

#### Scenario: A long issue title
- **WHEN** the step `implement` ran on an issue whose title doesn't fit a pull request title of 60 characters
- **THEN** the pull request's title is cut after a whole word, ends in `…` and has at most 60 characters

### Requirement: The run hands on its pull request
A run that opens a pull request SHALL hand on, for a later workflow, the repository, the pull request's
number, the full ID of the commit it pushed, the step and the number of its issue, as the run's artifact
`pull-request`. The commit SHALL be the one the run made, whatever the branch holds afterwards. A run that opens no pull request SHALL hand on
none of them.

#### Scenario: A run that opens a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, and the finalize job has opened pull request 8 there
- **THEN** the run's artifact `pull-request` names loom-e2e, 8, the full ID of the commit it pushed, `implement` and 7

#### Scenario: Someone else pushes right after
- **WHEN** someone pushes another commit to the step's branch before the pull request is opened
- **THEN** the artifact names the commit that the run pushed, not the newer one

#### Scenario: A run that opens none
- **WHEN** GitHub refuses the push or the pull request, or the step works on no issue
- **THEN** the run has no artifact `pull-request`

### Requirement: Findings are checked and shown
When a step's result is findings, the finalize job SHALL check their form, and SHALL show on the run page how many
there are of each weight, each one that weighs `block` or `soon`, and whether the agent was given the Task's discussion.
It SHALL fail when the form is wrong. It SHALL get no token that can write to a repository's code, push nothing and open no
pull request, whether the step works on an issue or not. No line of a finding SHALL act as a workflow command.

#### Scenario: Findings on the run page
- **WHEN** a review of a loom-e2e commit hands back one finding of each weight
- **THEN** the job passes, and the run page counts all three and shows the place and text of `block` and `soon`

#### Scenario: Nothing found
- **WHEN** a review hands back an empty list
- **THEN** the job passes, and the run page says that the review found nothing

#### Scenario: What the reviewer was given
- **WHEN** a review by a step that asks for the discussion and one by a step that doesn't have each passed, with findings or without
- **THEN** the first's run page says that the reviewer had the Task's discussion, and the second's that it had not

#### Scenario: Findings in the wrong form
- **WHEN** what the act job handed back isn't a list of findings, or one of them lacks its place or has another weight
- **THEN** the job fails, and the run page says what is wrong

#### Scenario: A finding that holds a workflow command
- **WHEN** a finding's text holds a line that is a GitHub workflow command
- **THEN** the run page shows the line, and the command doesn't act

#### Scenario: The token for the comment
- **WHEN** a review's findings have passed the check
- **THEN** the App's token that the job gets can write to the pull requests of the reviewed repository and to nothing else

### Requirement: A run hands on what its review counted
A run whose result is findings SHALL hand on, for a later workflow, the step, the commit it reviewed, whether its agent
was given the Task's discussion, and how many findings there are of each weight, as the run's artifact `review`.

#### Scenario: A review that is done
- **WHEN** the finalize job has passed the findings of the step `review-with-history`
- **THEN** the run's artifact `review` names the step, the commit, that the discussion was given, and the number of `block`, `soon` and `note` findings, and holds none of their text

### Requirement: A proposal's pull request holds one change
A patch of the step `propose` SHALL pass only when all it changes is in the folder of one change, directly under
`openspec/changes/`, whose name is a change's name.

#### Scenario: Two changes at once
- **WHEN** the step `propose` hands back a patch that adds the changes `count-words` and `count-lines`
- **THEN** the finalize job fails, no pull request is opened, and the run page names both

#### Scenario: A change in the archive
- **WHEN** the step `propose` hands back a patch that changes a file under `openspec/changes/archive/`
- **THEN** the finalize job fails, no pull request is opened, and the run page names the file

### Requirement: A proposal's pull request leaves its Task open
The pull request of the step `propose` SHALL refer to its Task without closing it. Its description SHALL say that merging it
approves the change to be built.

#### Scenario: A Task gets a proposal
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, "Count words", its agent handed back the title `words in a file are counted`, and its patch passed
- **THEN** loom-e2e has a pull request from `propose/7-count-words` to `main` with the title `docs: words in a file are counted`, whose description says that merging it approves the change to be built and whose last line is `Refs tunnel49/loom-e2e#7`, and nothing in its title, description or commit message closes issue 7

#### Scenario: The repo's check of a proposal
- **WHEN** loom's check `pr-title` runs on a pull request that the step `propose` opened for a Task whose title has 70 characters, with a title of 54 characters from its agent
- **THEN** it passes, and the title is `docs: ` and those 54 characters

### Requirement: The pull request shows the agent's report
When the agent left a report, the pull request that the step opens SHALL have it in one comment, as the
agent's own words and in a code fence it can't close. A report over 16 KiB SHALL be cut there, after a
whole character, and the comment SHALL say so. The report SHALL be nowhere in the pull request's title, its
description or the commit message. A comment that can't be made SHALL NOT undo the pull request.

#### Scenario: The agent's report is on the pull request
- **WHEN** the step's agent ended with a report and its patch became a pull request
- **THEN** the pull request has one comment, which holds the report, and its title, description and commit hold none of it

#### Scenario: A summary that tries to close its fence
- **WHEN** the agent's report holds ```` ``` ````, `Closes #1` and an image link
- **THEN** it is shown as text inside the fence, links no issue and shows no image

#### Scenario: A long report
- **WHEN** the agent's report is longer than 16 KiB
- **THEN** the comment holds its beginning, cut after a whole character, and says that it was cut

#### Scenario: No report
- **WHEN** the act job handed on a patch and no report
- **THEN** the pull request is opened without a comment, and the job succeeds

#### Scenario: GitHub refuses the comment
- **WHEN** GitHub opens the pull request and refuses the comment
- **THEN** the job succeeds, and the run page links the pull request and has a warning with GitHub's own message

### Requirement: A binary change is taken in every repository
A step's patch SHALL apply to the step's commit with the binary files it changes, adds or deletes, whether the
repository's object IDs are SHA-1 or SHA-256.

#### Scenario: Binary files in a SHA-256 repository
- **WHEN** a step's agent changes one binary file and adds another, both of which the policy allows, in a repository whose object IDs are SHA-256
- **THEN** the patch passes, and both files are in the result byte for byte as the agent left them

#### Scenario: Binary files in a SHA-1 repository
- **WHEN** the same happens in a repository whose object IDs are SHA-1
- **THEN** the patch passes, and both files are in the result byte for byte as the agent left them

### Requirement: A fix goes to the pull request it fixes
When the patch of the step `fix` has passed, the finalize job SHALL push it as one commit on the step's commit to the
branch of the pull request that the step works on, and link that pull request on the run page. It SHALL open no other, and
leave the title and description as they are. The agent's report SHALL be a comment there, as it is on a pull request that
a step opens. The run SHALL hand on the pull request with the commit it pushed.

#### Scenario: A fix on a pull request
- **WHEN** the step `fix` ran on the newest commit of loom-e2e's pull request 8, which is for issue 7, and its patch passed
- **THEN** the branch of pull request 8 has one more commit, holding the patch's changes, by the App; the run page links pull request 8, its title and description are unchanged, it has a comment with the agent's report, and loom-e2e has no new branch or pull request

#### Scenario: What a fix hands on
- **WHEN** the step `fix` has pushed its commit to pull request 8 for issue 7
- **THEN** the run's artifact `pull-request` names loom-e2e, 8, the full ID of the commit it pushed, `fix` and 7

#### Scenario: Someone pushed in the meantime
- **WHEN** the pull request got another commit while the agent worked
- **THEN** nothing is pushed, the job fails, and the run page says that the pull request has moved

#### Scenario: The pull request was closed in the meantime
- **WHEN** the pull request was closed or merged while the agent worked
- **THEN** nothing is pushed, the job fails, and the run page says that the pull request is no longer open

### Requirement: The pull request gives the change's reason
When a step built the OpenSpec change that its issue names, the pull request's Why SHALL be the Why of that change's
proposal in the commit the step worked on, without its paragraph on the Task, followed by a link to the issue.
A paragraph SHALL stand on one line. Without a reason to give, the pull request SHALL be opened all the same, and its Why SHALL say
which issue asks for it.

#### Scenario: The reason of a named change
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, which names a change whose proposal says why in two lines, and then which Task it is for
- **THEN** the pull request's Why holds the two lines as one, and a link to issue 7, and not the proposal's paragraph on its Task

#### Scenario: An issue that names no change
- **WHEN** the step `implement` ran on an issue that names no change
- **THEN** the pull request's Why links the issue and says that it asks for this

#### Scenario: A proposal without a reason
- **WHEN** the step `implement` built a change whose proposal has nothing under `## Why`
- **THEN** the pull request is opened, and its Why links the issue and says that it asks for this

### Requirement: A review's findings are a comment on the pull request
Once a review's findings have passed the check, each open pull request whose newest commit is the reviewed one SHALL get
one comment. It SHALL name the step, link its definition as the review ran with it and the review's run, and give the count
of each weight. It SHALL hold the place and text, in a code fence they can't close, of each `block` and `soon` finding that
got no thread. A comment or thread that isn't made SHALL NOT make the job fail.

#### Scenario: A review with findings
- **WHEN** the step `review` hands back one finding of each weight for the newest commit of the open pull request 42
- **THEN** pull request 42 gets one comment, which names `review`, links `config/sandbox/review.yaml` at the commit of loom that the review ran with, links the run, counts all three, says that two of them are threads, and holds the text of none

#### Scenario: A review in a sandbox
- **WHEN** the step `review` ran in the sandbox `rust`, and hands back its findings for the newest commit of an open pull request
- **THEN** the comment names `review`, and links `config/sandbox/review-rust.yaml` at the commit of loom that the review ran with

#### Scenario: A review that found nothing
- **WHEN** the review hands back an empty list
- **THEN** the pull request gets one comment, which says that `review` found nothing

#### Scenario: Two reviewers
- **WHEN** the steps `review` and `review-with-history` have each reviewed the pull request's newest commit
- **THEN** the pull request has a comment of each, which names that step

#### Scenario: A finding that tries to act
- **WHEN** a finding that got no thread holds ```` ``` ````, `Closes #1`, a user's name after an `@` and an image link in its place or text
- **THEN** all of it is shown as text inside the fence

#### Scenario: Long findings
- **WHEN** the findings that got no thread are longer than 16 KiB
- **THEN** the comment holds their beginning, cut after a whole character, and says that it was cut and where the rest is

#### Scenario: The pull request has moved on
- **WHEN** the reviewed commit is in no pull request, in a closed one, or in an open one that has a newer commit
- **THEN** no comment and no thread is made, the job succeeds, and the run page says that no open pull request has that commit as its newest

#### Scenario: GitHub refuses
- **WHEN** GitHub refuses to list the pull requests or to make the comment
- **THEN** the job succeeds, and the run page has the findings and a warning with GitHub's own message

#### Scenario: GitHub refuses a thread
- **WHEN** GitHub refuses every place for one finding's thread and takes the other findings' threads
- **THEN** the job succeeds, the comment holds that one finding's place and text, and the run page has a warning with GitHub's own message

### Requirement: A finding to deal with is a thread
Once a review's findings have passed the check, each open pull request whose newest commit is the reviewed one SHALL get a
review thread for each finding that weighs `block` or `soon`. The thread SHALL be on the line that the finding names. Where
GitHub takes none there, it SHALL be on the file, and for a file that the pull request doesn't change, on the first file that
it does. It SHALL name the reviewer and the weight, link the run, and hold the finding's place and text in a code fence.

#### Scenario: A finding on a changed line
- **WHEN** the step `review` hands back a `block` finding at `internal/tally/tally.go:12` for the newest commit of the open pull request 42, which changes that line
- **THEN** pull request 42 has a thread on line 12 of that file, which names `review` and `block`, links the run, and holds the finding's place and text

#### Scenario: A finding away from the change
- **WHEN** a `soon` finding names a line that GitHub takes no thread on, in a file that the pull request changes, or names that file and no line
- **THEN** the pull request has a thread on the whole file, with the finding's own place in its text

#### Scenario: A finding in another file
- **WHEN** a finding's place is a file that the pull request doesn't change, or is no path at all
- **THEN** the pull request has a thread on the first file it changes, with the finding's own place in its text

#### Scenario: A note
- **WHEN** a review hands back one `note` and nothing else
- **THEN** the pull request gets no thread

#### Scenario: A thread that tries to act
- **WHEN** a finding's place or text holds ```` ``` ````, `Closes #1`, a user's name after an `@` and an image link
- **THEN** all of it is shown as text inside the fence of its thread

#### Scenario: A long finding
- **WHEN** a finding is longer than 16 KiB
- **THEN** its thread holds its beginning, cut after a whole character, and says that it was cut and where the rest is

### Requirement: A record's pull request makes the decision
The pull request of the step `record` SHALL close its issue. Its description SHALL say that merging it makes the decision.

#### Scenario: An issue gets a record
- **WHEN** the step `record` ran on issue 9 of loom-e2e, "Where counts are kept", its agent handed back the title `counts are kept in one table`, and its patch passed
- **THEN** loom-e2e has a pull request from `record/9-where-counts-are-kept` to `main` with the title `docs: counts are kept in one table`, whose description says that merging it makes the decision and whose last line is `Closes tunnel49/loom-e2e#9`

#### Scenario: The repo's check of a record
- **WHEN** loom's check `pr-title` runs on a pull request that the step `record` opened for an issue whose title has 70 characters, with a title of 54 characters from its agent
- **THEN** it passes, and the title is `docs: ` and those 54 characters

### Requirement: A proposal links the page of its design
The description of a pull request that the step `propose` opens SHALL begin with a link to the page of its design, written out
as an address, and SHALL say there that the page comes a few minutes later. It SHALL have that link once. A pull request whose
change has no `design.md`, and one of any other step, SHALL have no such link.

#### Scenario: A proposal with a design
- **WHEN** the step `propose` opens a pull request for issue 7 in loom-e2e, with a change that has a `design.md`
- **THEN** its description has `https://tunnel49.github.io/starling/loom-e2e-7.html` once, in its first line, which says that the page comes a few minutes later, and `## What` comes after it
- **AND** loom's check `pr-title` passes on it

#### Scenario: A proposal without a design
- **WHEN** the change has no `design.md`
- **THEN** the description has no link to `tunnel49.github.io/starling`

#### Scenario: A pull request that builds a change
- **WHEN** the step `implement` opens a pull request
- **THEN** its description has no link to `tunnel49.github.io/starling`

### Requirement: A proposal's design is recorded on request
When the step `propose` has opened a pull request whose change has a `design.md`, the finalize job SHALL ask
`tunnel49/starling` once to record it, with the repository, the issue, the pull request and its title, the commit it pushed
and the change's name. The run SHALL hand on whether it asked, and GitHub's message when that failed. A request that fails SHALL
leave the pull request and the job's result as they are.

#### Scenario: A proposal with a design
- **WHEN** the step `propose` has opened pull request 690 for issue 652 in `tunnel49/loom`, titled `docs: designs can be heard on a site`, with the change `publish-the-recording` and its `design.md`
- **THEN** GitHub gets one `repository_dispatch` for `tunnel49/starling`, of the type `record-a-design`, with `loom`, 652, 690, that title, the pushed commit's full SHA and `publish-the-recording`
- **AND** the run's artifact `pull-request` says that a recording was asked for

#### Scenario: A proposal without a design
- **WHEN** the change of the pull request has no `design.md`
- **THEN** GitHub gets no request, the job succeeds without a warning, and the artifact says nothing about a recording

#### Scenario: GitHub refuses the request
- **WHEN** GitHub answers the request with 404 and "Not Found"
- **THEN** the job shows a warning with that message, the artifact holds it, and the pull request stays open

#### Scenario: Another step
- **WHEN** the step `implement` has opened a pull request
- **THEN** no recording is asked for

### Requirement: A fix's answers go in the threads
Once the step `fix` has pushed its commit, the finalize job SHALL write each of its agent's answers in the thread it is for.
An answer SHALL say whether the thread is fixed or for a person, link the commit and the run, and hold the agent's words in a
code fence they can't close, cut after 16 KiB. An answer that can't be written, or a thread that can't be resolved, SHALL NOT
make the job fail.

#### Scenario: A fixed thread
- **WHEN** the step `fix` has pushed a commit to pull request 8, and its agent says of a reviewer's open thread that it is fixed
- **THEN** the thread has an answer with the agent's words and a link to that commit, and is resolved

#### Scenario: A thread for a person
- **WHEN** the agent says of a reviewer's open thread that it is for a person, and why
- **THEN** the thread has an answer that says so with the agent's reason, and stays open

#### Scenario: A thread without an answer
- **WHEN** the agent answers one of two open threads
- **THEN** the other gets no answer and stays open, and the run page has a warning that links it

#### Scenario: An answer that tries to act
- **WHEN** an answer holds ```` ``` ````, `Closes #1`, a user's name after an `@` and an image link
- **THEN** all of it is shown as text inside the fence

#### Scenario: Nothing is pushed
- **WHEN** the patch is rejected or changes nothing, or the pull request has moved or is closed
- **THEN** no thread gets an answer and none is resolved

#### Scenario: GitHub refuses an answer
- **WHEN** GitHub refuses the answer in one thread and takes the one in another, and both are fixed
- **THEN** the first stays open, the second is resolved, the job succeeds, and the run page has a warning with GitHub's own message

### Requirement: Only a fixed thread of the factory's is resolved
The finalize job SHALL answer only in open threads on the pull request it pushed to that the factory's own App started. It SHALL
resolve one only when the agent says that it is fixed and nobody but the App has written in it.

#### Scenario: A thread that a person wrote in
- **WHEN** a person has written in a reviewer's thread, and the agent says that it is fixed
- **THEN** the thread gets the answer and stays open

#### Scenario: Not a thread of the reviewers
- **WHEN** the agent hands back an answer for a thread that a person started, for a resolved one, and for an ID that is no thread on the pull request
- **THEN** none of them is answered or resolved, the job succeeds, and the run page has a warning that names each

### Requirement: An answer is checked and shown
When a step's result is an answer, the finalize job SHALL check its form, and SHALL show the answer on the run page, or say
there that nothing needs one. It SHALL fail when the form is wrong. It SHALL get no token that can write to a repository,
push nothing, open no pull request and write no comment. No line of an answer SHALL act as a workflow command.

#### Scenario: An answer on the run page
- **WHEN** the step `discuss` hands back a reply, something it understood, a question with a suggestion and something open
- **THEN** the job passes, and the run page shows all of them

#### Scenario: Nothing to answer
- **WHEN** the step hands back an answer with all four parts empty
- **THEN** the job passes, and the run page says that nothing needs an answer

#### Scenario: An answer in the wrong form
- **WHEN** what the act job handed back isn't an answer, lacks one of the four parts, or has a question without a suggestion
- **THEN** the job fails, and the run page says what is wrong

#### Scenario: An answer that holds a workflow command
- **WHEN** a reply holds a line that is a GitHub workflow command
- **THEN** the run page shows the line, and the command doesn't act

#### Scenario: No right to write
- **WHEN** the answer of a step that works on an issue has passed the check
- **THEN** the job doesn't sign in as the App, and there is no new branch, pull request or comment

### Requirement: A run hands on its answer
A run whose result is an answer SHALL hand on, for a later workflow, the checked answer, whether anything needed one, and the
address of the newest comment that its agent was given, as the run's artifact `answer`. That address SHALL be the one that
the prepare job read, whatever the agent says.

#### Scenario: An answer that is handed on
- **WHEN** the finalize job has passed an answer with one question, or one with all four parts empty
- **THEN** the artifact `answer` holds the first word for word and says that an answer was needed, or says of the second that none was, and names the newest comment that the agent was given

#### Scenario: A comment that comes later
- **WHEN** someone with Write in loom comments on the issue after the prepare job has read the discussion
- **THEN** the artifact names the comment before that one

#### Scenario: A comment that was left out
- **WHEN** the newest comment on the issue is by someone without Write in loom, and the one before it by someone with Write
- **THEN** the artifact names the one before it

#### Scenario: No comment to name
- **WHEN** the agent was given no comment
- **THEN** the artifact holds the answer and an empty address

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

### Requirement: Tasks are checked, shown and handed on
When a step's result is Tasks, the finalize job SHALL check their form, show on the run page the Story's cases, the Tasks and what is
unclear, or why the Story is turned down, and hand all of it on as the run's artifact `tasks`. It SHALL fail and hand on nothing when the
form is wrong. It SHALL get no token that can write to a repository, and SHALL file nothing itself.

#### Scenario: Tasks and a question
- **WHEN** the step `split` hands back a case, two Tasks, the second after the first, and a question with a suggestion
- **THEN** the job passes, the run page shows the case, the two titles with their changes and the question, the artifact `tasks` holds all of it word for word, and the job doesn't sign in as the App

#### Scenario: Two empty lists
- **WHEN** the step hands back a case, no Task and nothing unclear
- **THEN** the job passes, the run page says that there is nothing to file, and the artifact holds the case and two empty lists

#### Scenario: The Story is turned down
- **WHEN** the step hands back a reason for turning the Story down and two empty lists, with or without cases
- **THEN** the job passes, the run page says that the Story is turned down and why, and the artifact holds the reason word for word

#### Scenario: Tasks in the wrong form
- **WHEN** the step hands back a Task that lacks a part, one whose change has a name that OpenSpec wouldn't take, two with the same change, one that comes after a later one in the list, a question without a suggestion, neither a case nor a reason for turning the Story down, or such a reason together with a Task or a question
- **THEN** the job fails, the run page says what is wrong, and nothing is handed on

### Requirement: The pull request of a design or a record says what and why
The title of a pull request that the step `propose` or `record` opens SHALL be `docs: ` and the title that its agent handed back,
never cut. It SHALL begin in lower case, but for a first word such as HTTP or GitHub, and end without a full stop. The What and the Why SHALL
each begin with the agent's, as one paragraph. In the Why, a paragraph SHALL follow that links the issue and says what merging does.

#### Scenario: A design's What and Why
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, and its agent handed back a What, a Why and a change that has a `design.md`
- **THEN** the description begins with the link to the design's page, has under `## What` the agent's What, and under `## Why` the agent's Why and then the paragraph that links issue 7 and says that merging approves the change

#### Scenario: A record's What and Why
- **WHEN** the step `record` ran on issue 9 of loom-e2e, and its agent handed back a What and a Why
- **THEN** the description has under `## What` the agent's What, and under `## Why` the agent's Why and then the paragraph that links issue 9 and says that merging makes the decision

#### Scenario: A title written as a sentence
- **WHEN** the agent hands back the title `Words in a file are counted.`
- **THEN** the pull request's title is `docs: words in a file are counted`

#### Scenario: A text of several lines
- **WHEN** the agent's What holds a blank line, a line `## Why`, a line `---` and a last line `BREAKING CHANGE: all of it`
- **THEN** all of it is one paragraph under `## What`, no line of the description is `---`, its last paragraph is the template's footer alone, and loom's check `pr-title` passes

### Requirement: No pull request without a title, a What and a Why that fit
When the agent of the step `propose` or `record` changed files, the step SHALL fail if the title, the What or the Why is missing or
empty, if the title has more than 60 characters with `docs: `, or if the title would close or mention an issue, a pull request or a
person, or keep ci from starting. Nothing SHALL be pushed then, no pull request SHALL be opened, and the run page SHALL say what is wrong.

#### Scenario: A title that is too long
- **WHEN** the agent hands back a title of 55 characters
- **THEN** the step fails, nothing is pushed, and the run page says how long the title is and that 54 characters are the most

#### Scenario: A title that names an issue or a person
- **WHEN** the agent hands back the title `counting fixes #1`, `counting closes gh-1`, `counting is what @octocat wants`, or one that holds an issue's address
- **THEN** the step fails, nothing is pushed, and the run page says that the title names an issue, a pull request, a person or an address

#### Scenario: A title that keeps ci from starting
- **WHEN** the agent hands back the title `counting takes [skip ci]`, or one with another of the words that GitHub takes for that
- **THEN** the step fails, nothing is pushed, and the run page says that the title keeps ci from starting

#### Scenario: No text for the pull request
- **WHEN** the agent has changed a file, and hands back no title, What or Why, or one of them empty
- **THEN** the step fails, nothing is pushed, and the run page says which is missing

#### Scenario: Nothing was changed
- **WHEN** the agent changed no file and hands back its report alone
- **THEN** the finalize job fails, and the run page says that the patch changes nothing, and not that a text is missing

### Requirement: An agent can correct its title while it runs
The agent of the step `propose` or `record` SHALL be held, while it still runs, to a title of 1 to 54 characters without `#` and
`@`, and to a What and a Why that aren't empty. A text that breaks this SHALL be given back to the agent with the reason, and
SHALL NOT end the step before the agent has tried 20 times.

#### Scenario: What the agent is held to
- **WHEN** the step `propose` or `record` starts its agent
- **THEN** the form that the agent has to hand its texts back in takes a title of 54 characters, and takes none of 55 characters, no empty one and none that holds `#` or `@`, and the agent has 20 tries

### Requirement: An agent's What and Why act on nothing
What an agent wrote in the What and the Why SHALL be text and nothing else, both in the description, which GitHub reads as Markdown,
and in the commit message, which it reads as it is written. It SHALL close and mention no issue, pull request or person, and add no
link, image, heading, HTML or footer, and SHALL NOT keep ci from starting. A person SHALL still be able to read every word of it in both.

#### Scenario: A What and a Why that try to act
- **WHEN** the agent's What or Why holds `Closes #1`, `Fixes tunnel49/loom#1`, `resolves GH-1`, `tunnel49/loom/issues/1`, an issue's address with `https://` and one with `www.`, `@octocat`, `&#35;1`, `\#1`, `GH\-1`, `&#64;octocat`, `[skip ci]`, an image link and the beginning of an HTML comment
- **THEN** every word is still there to read, and outside the template's own text the description holds no reference, mention, address, image or HTML, and nothing that keeps ci from starting, whether it is read as Markdown or as it is written

### Requirement: A proposal that changes nothing hands on the reason
When the patch of the step `propose` changes nothing and its agent left a report, the finalize job SHALL hand that report on
word for word, for the flow that ran the step, as the run's artifact `no-change`. The job SHALL still fail, and say that the
patch changes nothing. When the job fails for another reason, or the step is another one, it SHALL hand on no such artifact.

#### Scenario: The agent's reason is handed on
- **WHEN** the step `propose` hands back an empty patch and the report "The Task takes two changes."
- **THEN** the finalize job fails and says that the patch changes nothing, and the artifact `no-change` holds that report word for word and nothing else

#### Scenario: No reason to hand on
- **WHEN** the step `propose` hands back an empty patch without a report, or a patch that is rejected with a report
- **THEN** the finalize job fails, and there is no artifact `no-change`

#### Scenario: Another step changes nothing
- **WHEN** the step `implement` hands back an empty patch and a report
- **THEN** the finalize job fails and says that the patch changes nothing, and there is no artifact `no-change`

### Requirement: A built commit carries the result of its tests
The message of the commit that finalize pushes for the Step `implement` SHALL hold, after the title, the result of the last run of the tests
that ran by themselves, the ID of the commit's git tree, and whether finalize archived the Change after the run. The result SHALL come from
that run alone. It SHALL link, close and mention nothing on GitHub, and SHALL NOT keep ci from starting. Without a result that can be read,
the message SHALL be the title alone, and the job SHALL go on.

#### Scenario: All tests passed
- **WHEN** all tests passed in the root and in `build/` when the agent of `implement` said that it was done, and its patch passes
- **THEN** the pushed commit's message has the title as its first line, and then says that the tests of both folders passed, with the ID of the commit's own tree, and the pull request's title and description hold nothing of it

#### Scenario: Several runs
- **WHEN** a test failed when the agent first said that it was done, and all passed when it said so again after a change
- **THEN** the pushed commit's message says that all passed, and doesn't name the test that failed before

#### Scenario: Handed on with a failing test
- **WHEN** `TestFlowName` fails in `build/`, a package there doesn't build, all tests pass in the root, and the agent says again that it is done without having changed a file, with a report that says that all tests pass
- **THEN** the pushed commit's message names the test, the package as one that didn't build, `build/` as their folder, and the root as a folder in which all passed

#### Scenario: The last run was stopped
- **WHEN** a test failed when the agent first said that it was done, and the run after its next change was stopped at the hook's time limit
- **THEN** the pull request is opened, and the pushed commit's message is the title alone

#### Scenario: Nothing was tested
- **WHEN** the Step `implement` ran for a repository without a `go.mod`, or for one whose Go modules have no tests
- **THEN** the pull request is opened, and the pushed commit's message is the title alone

#### Scenario: The agent prints a result of its own
- **WHEN** a test fails when the agent says that it is done, and a command that the agent ran printed the line that the hook writes when all tests pass
- **THEN** the pushed commit's message names the failing test, and doesn't say that all passed

#### Scenario: The Change is archived after the run
- **WHEN** finalize has merged the built Change into the specs and archived it in one run, and in another has left it, since a task isn't ticked
- **THEN** the first commit's message says that the Change was archived after the tests ran, and the second's doesn't

#### Scenario: A test's name that tries to act
- **WHEN** the tests that failed are named `TestA/closes_loom#12`, `TestA/#00`, `TestA/@octocat`, `TestA/GH-1` and `TestA/https://example.com/1`
- **THEN** the pushed commit's message holds no reference, mention or address that GitHub acts on, and a reviewer of that commit is told the five names as `go test` printed them

#### Scenario: The result can't be read
- **WHEN** the act job handed on a patch that passes and a result that finalize can't read
- **THEN** the pull request is opened, the pushed commit's message is the title alone, and the job's log says that the result couldn't be read

#### Scenario: Another Step
- **WHEN** the Step `fix`, `propose` or `record` has pushed a commit
- **THEN** its message holds no result of tests
