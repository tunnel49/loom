## Summary

The agent that writes the code in our factory also writes the tests for it. That is a bit like marking your own exam. A test
can pass and still show nothing, and today nobody looks for that. Why not simply ask one of the reviewers we have? Because
they read the code too, and once you have read the code, the test beside it looks fine. So this reviewer doesn't get the code.
It gets what was promised, and the tests, and it asks one thing: if the promise were broken, would any test notice? So what
could go wrong? It can be mistaken about something it can't see, and then you have one more conversation to close before the
change goes in. It can also miss things, since it only reads the tests and can't run them. And each build takes a little
longer. If you say yes, somebody finally looks at the tests for their own sake. We also learn whether it pays to have them
written by someone else from the start.

## Script

Setting: the factory has built a change, and its reviewers are looking at it.

Actors: Narrator; Builder, who wrote the code and the tests; Reader, who gets only the tests; Owner, who decides.

### Scene 1: A test that shows nothing

**Builder:** An empty list gives a friendly message. There is a test for it, and it passes.

**Reader:** Your test only looks at whether the program ends well. It would pass with no message at all.

**Builder:** The code does print it. Look.

**Reader:** I can't, and that is the point. I put it on the line of the test.

*What the tests' reviewer is asked*

### Scene 2: No test at all

**Reader:** There is a promise here about a list that is too long. I went through every test, the old ones too. None of them shows it.

**Narrator:** The finding names the promise, and says that it has no test.

*What the tests' reviewer is asked*

### Scene 3: The Reader is mistaken

**Reader:** This test asks a helper for the answer, and I can't see what the helper does. I think that it proves nothing.

**Owner:** The helper is fine. I say so, and close the conversation.

**Narrator:** That took the Owner a minute. If it happens a lot, the question put to the Reader has to be better.

*What the tests' reviewer is asked*

### Scene 4: The code almost slips in

**Narrator:** The Reader also gets a page with everything that changed. Until now that page had the code on it, whoever read it.

**Reader:** Mine has only the changes to the tests. Of the rest I don't even see the names.

*Code and tests in one commit; What the tests' reviewer finds*
