## Summary

After each build we show how much of Temporal it used and what that costs. Temporal doesn't always tell us how often a piece of work was tried, for
example when somebody cancelled it halfway. Today we then guess, from the time that went by. You can't see that it is a guess, and on a slow
machine it comes out too high, so one of our tests fails there for no good reason. With this Change we count only what Temporal wrote down, and
one sentence says what may be missing. What could go wrong? The numbers can now be a little too low, and so a warning about cost could come a little
later than it should. We expect that to be rare, because most work is done in a single try, and Temporal's own page still shows what is really
billed. If you say yes, you say yes to a number that may lack a few tries, instead of one that holds a guess.
