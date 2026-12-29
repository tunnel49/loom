## Summary

The factory's reviewers read each change before it is merged, and they often run the tests to see for themselves. But a reviewer may
not write in its copy of the code. Some of our tests write or delete files right where they stand, so they fail there, although nothing is
wrong with the change. The reviewer then has to find out that it is looking at a false alarm. With this change, a reviewer can do what it
likes in its copy, and is told so. Doesn't that open a door? Hardly. The copy is thrown away when the review ends, and only the list of
findings comes out, as before. That is also why we allow it for reviews alone: from the agents that write code, the files do come out. So
what could go wrong? A reviewer could change a file, forget that it did, and report its own edit as a fault. Then a finding is wrong, and
whoever reads it has to notice. If you say yes, reviewers may write everywhere in their copy, and nobody else gets more than today.
