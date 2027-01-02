## Summary

Every agent works in a closed container, and we rely on that container to hold it. Today we check the machine around it, and we try the same kind of
container in our tests. But nobody looks at the very container that an agent is about to get. With this change, a small program of ours goes
in first. It asks five things. Is this really the protected kernel? Is the agent an ordinary user, with no way to become root? Has it no special
rights? Is sudo absent? And is Docker out of reach? Only when all five answers are good does the agent start, in that same container. If not, the job
stops, the public log says why, and the model hasn't cost anything yet. What could go wrong? These checks stand in front of every agent in every
repository. If one of them is wrong, or if a new version of the protected kernel gives itself another name, nothing gets built until we put that
right. We take that over an agent that runs without its protection. Each run also gets some seconds longer. If you say yes, you accept that
the factory stops when it can't tell whether an agent is held.

## The order of events

```mermaid
sequenceDiagram
  participant J as The job act
  participant C as The checks, in the agent's container
  participant A as Claude Code, in the same container
  participant L as The job's log
  J->>C: start the container
  C->>L: each check, passed or failed and why
  alt every check passed
    C->>A: start, in place of the checks
    A-->>J: what it made
  else
    C-->>J: failed, and the job fails
  end
```

## Choices

- **What gets past everything else without this guard:** a container that runs without gVisor, or with more rights than we gave it. One
  failure, in Podman, in gVisor's setup or in our own flags, is enough, and the agent's pull request looks the same.
- **gVisor is told by the kernel's name for itself.** It is one read and the same in both images. Something that wants to deceive us could
  use the same name, but nothing of the agent's has run yet.
- **`no_new_privs` stands for "can't become root".** The images have setuid programs, so that there are none can't be the check. To try each of them
  would be slow, and would say less.
- **All checks run, also after one has failed.** The log then tells everything at once.
- **sudo and Docker by what is there, not by trying them.** With `no_new_privs`, sudo fails even where it is installed, so trying it would hide that
  the image has it. The images have no program `docker`, so calling it, as the check on the machine does, would always pass.
