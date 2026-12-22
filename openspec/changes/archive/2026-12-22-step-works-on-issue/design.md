## Context

The prepare job reads GitHub with its own job token. Tried on a hosted runner: loom's job token can
check out another public repo and read its issues with who wrote them, but GitHub refuses it a
user's role there ("Resource not accessible by integration"). It can read roles in loom.

Most issues are written by an agent through the account `t49-wren`, which has the role Write, so
it isn't an operator (ADR 0007).

## Goals / Non-Goals

**Goals:** the agent gets only text that an operator stands for.

**Non-Goals:** an issue's comments; repos the job token can't read (private ones).

## Decisions

1. **An operator is one of loom's.** The run is loom's and spends loom's credentials. Reading the role
   in the target repo would take a new GitHub App with access to every repo.
2. **Whoever last wrote the issue stands for all of it.** The last write is the latest of opening it,
   changing its text and renaming it. So an operator takes over an issue an agent wrote by editing it
   once, from any device, and a later change by anyone else undoes that. Asking that an operator wrote
   every version would mean that no issue an agent filed could ever be used.
3. **The text and who wrote it come from one request (GraphQL),** so the text can't change between
   the check and its use.
4. **The issue travels in a file of its own in prepare's artifact,** empty when there is none. The
   definition handed on stays the one on loom's `main`.

## Risks / Trade-offs

- An operator who fixes a typo in an issue takes over the rest of its text unread. → They see all of
  it on the page they edit, and the result is still a pull request.
