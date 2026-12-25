## Summary

The agent works in a closed room, and there must be no key in it. We built the room that way. But does anyone ever look?
Hardly. One test glances at the one place where the most important key would never show, even if it were there. So if a later
change left a key inside, we wouldn't know. With this change, a program goes into the room, as the agent does, and turns
everything over. It must find nothing. But how do we know that it searches well? We hide keys there ourselves, and it has
to find every one. So what could go wrong? The keys in the test are made up, so it can't see a mistake that only a real run
makes. And when the factory gets a new kind of key, somebody has to tell the test. The agent that builds this can't try it
out, either. Our checks on the pull request do that. If you say yes, nothing in the factory works differently. You only hear
about it when a key gets in.

## Script

Setting: the closed room that the factory's agent works in.

Actors: Narrator; Searcher, a program that looks for keys; Builder, who changes the factory.

### Scene 1: An empty room

**Narrator:** Outside the door hang all the keys of the job. The searcher goes in, as the agent would.

**Searcher:** I looked in every drawer, and in the pockets of everyone in here. There is one label that says "key", and
nothing hangs on it.

**Narrator:** That label is meant to be there. Without it, the agent's tool won't start.

*A program looks for the job's tokens*

### Scene 2: Someone hid them

**Narrator:** Now we hide the keys ourselves, to see whether the searcher is any good.

**Searcher:** One in a pocket, one in the desk, one behind the bookshelf. Here is the list.

**Narrator:** It has them all. So when it says that a room is empty, we can believe it.

*A program looks for the job's tokens*

### Scene 3: A change goes wrong

**Builder:** I pass a few more settings into the room. That will save some time.

**Searcher:** One of your settings is a key.

**Narrator:** The check on the pull request fails and says which key it is and where it lies. The change doesn't go in.

*A program looks for the job's tokens*
