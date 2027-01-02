## Summary

When the factory changes one of our projects, a few reviewers can read the change before you do. What they find, anyone can read. So
a project has to agree to it first. Today the factory keeps a list of those that did, in its own code, and every new project means
changing the factory. From now on each project says it itself, with one label in the file that describes it. Where the label is
missing, nobody reviews, and the page of the run says so. So what could go wrong? Three projects are reviewed today, and each needs its
label before we switch over, or its reviews stop that day. And the factory now has to ask GitHub before each review. If GitHub doesn't
answer for two minutes, the change gets no review. The page then warns you, and you can start the review again by hand. If you say yes,
you say yes to this: whoever can change a project's main branch decides whether its findings are public.

## When it asks

```mermaid
sequenceDiagram
  participant F as The flow
  participant S as implement or fix
  participant R as The repository's main
  participant V as The reviewers
  F->>S: runs, not in the flow review
  S->>F: the commit it pushed
  F->>R: catalog-info.yaml?
  alt its own Location says allowed
    F->>V: review the commit
  else anything else, or no answer
    F->>F: says why on the page
  end
```

## Choices

- **A label on another repository's `Location` doesn't count,** as for Tasks without a signature. So a copied file makes no findings public.
- **Asked again for 2 minutes,** unlike for a signature, where there is one try. There, a run that stops has done nothing yet. Here the code is
  written, and would go on without its review.
- **A second small reader in `build/`.** To share the one in `internal/`, the two Go modules would have to be tied together, in files that the
  factory's agent can't change.
- **No code for flows that are open at the merge.** It would be needed once. Waiting until none is open does the same.
