# Spec Delta

## Purpose

Says how an agent step's patch is checked against its definition before anything is pushed, and
how a valid one becomes a pull request.

## ADDED Requirements

### Requirement: Pushed only to the step's own branch
A valid result SHALL be committed with modes from git and pushed only to the step's own branch,
as a fast-forward of the step's commit; never to `main`, never forced, never `.github/workflows/`
(the pushing token has no `workflows` permission, which finalize's App manifest sets).

#### Scenario: The branch moved
- **WHEN** the step's branch has a commit the step didn't start from
- **THEN** the push is refused and the step fails

### Requirement: The pull request is written from templates
The pull request's title, body and commit message SHALL come from fixed templates; the agent's
summary SHALL appear only in the body, in a code fence it can't close, within a size limit.

#### Scenario: A summary that tries to close its fence
- **WHEN** the agent's summary holds ```` ``` ````, `Closes #1` and an image link
- **THEN** the pull request body shows them as text inside the fence, links no issue and shows no image
