## Summary

Three reviewers look at every commit that the factory builds, and each of them starts by wondering whether the tests pass. In more than half of the
reviews we counted, a reviewer ran all of them again to find out. But the factory had just run them. It only kept the answer to
itself. With this change the answer travels with the commit, in its message, and each reviewer reads it before it begins. If a test failed, it
hears which one. Why the message? A review starts from nothing but a commit, so what it should know has to come with that commit. What could go
wrong? A reviewer might trust a result that no longer fits. So the message says exactly which files the result is for, and if anyone changes even
one of them, the reviewers hear nothing. They also hear what the factory itself changed after the tests, since nothing has tested that. And a
reviewer who is told that all is well may look less closely. That we can only see in use. If you say yes, reviewers start with a fact that
they had to work out before, and nobody forbids them to run the tests all the same.

## The order of events

```mermaid
sequenceDiagram
  participant H as Test run in the agent's sandbox
  participant A as Job act
  participant F as Job finalize
  participant C as The commit
  participant P as Job prepare of a review
  participant R as Reviewer
  H->>A: the last result
  A->>F: the result, encrypted
  F->>F: archives the Change
  F->>C: title, result, tree ID, whether it archived
  P->>C: reads the message
  alt the tree is the commit's, and it isn't on main
    P->>R: the result, before the Change
  else no result, or another tree
    P->>R: nothing about tests
  end
```

## Choices

- **The commit's message, and not a note, a status or an artifact.** A review's run is told a Step, a repository, an issue and a commit. A git note or a
  ref of its own would be one more thing to push and to fetch. A commit status needs a right that the App doesn't have, and an artifact needs the ID of the
  build's run, for which there is no input.
- **The tree's ID, and not the commit's.** The commit's own ID can't be in its message. A message that someone keeps while changing the
  commit names a tree that is no longer the commit's.
- **The names of failing tests are the agent's words.** They are the first such words in the message of a commit that `implement` built, so they must not
  link, close or mention anything.
