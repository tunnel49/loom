## Summary

Our setup scripts have tests, and an agent can run them. But nearly all of them fail in its sandbox, even when the scripts are fine,
because one small program is missing there. So a failure tells the agent nothing. With this change, that program is part of what every
agent's sandbox is made from. We take one fixed version, and the build stops if the file isn't exactly the one we chose. From then on,
each pull request that changes code also runs the setup tests in the agent's sandbox, so we notice when they stop working there. What could
go wrong? Our version may differ from the one on GitHub's machines, and a test could fail because of that. Then the pull request shows it
before anything is merged. If you say yes, you say yes to one more program to keep up to date. Agents don't have it right away: a later
pull request has to switch them to the new sandbox. And the agents that write our code don't get to see the setup scripts, so for them these
tests keep failing until somebody opens those files to them.
