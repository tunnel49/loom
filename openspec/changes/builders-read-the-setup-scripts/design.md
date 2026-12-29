## Summary

The factory's agents can change the tests of our setup scripts, but they can't see the scripts themselves. So these tests always
fail for them, and a failure tells them nothing. With this Change, the agents that build or correct code can read the scripts and
run them. Can they change them? No. That stays with people, as it is today. What could go wrong? Little: the scripts are public
already, and the agent has no network and no token to use them with. The tests still won't pass right away, because they
also need a small tool that the agents don't have yet. That comes separately. If you say yes, the agents see one more folder, in
every repository that has it.
