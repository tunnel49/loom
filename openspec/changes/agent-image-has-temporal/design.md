## Summary

Part of our code runs on Temporal, the service that keeps track of each build. Many of its tests need a small Temporal server, and an agent's
sandbox has none. There, these tests step aside, and the agent sees only passes, also when it has just broken something. With this change,
the server is part of what every agent's sandbox is made from. It is the very same one that checks our pull requests, and a test fails when
somebody updates one and forgets the other. So what could go wrong? Nobody has run this server inside our sandbox yet. The agent
that builds this can't try it either, so the checks on its pull request are the first real run, and it may take a second round. The tests have
five minutes there, and we don't know yet how many they need. Those checks also get longer, because they run these tests a second time, in the
sandbox. If you say yes, you say yes to that, to a bigger sandbox image, and to one more program to update in two places. Agents don't have it
right away: a later pull request has to switch them to the new image.
