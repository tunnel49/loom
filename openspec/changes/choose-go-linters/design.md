## Summary

Our checks tell us whether the tests pass. They say little about how the code is written. An error can be dropped on the
floor, and a function can grow until nobody can follow it, and all is green. This change picks a small set of linters, which
are programs that look for exactly such things. Why small? Because with every linter switched on, there are thousands of
complaints, and nobody listens to thousands of complaints. The ones we pick find only a handful in our code today. Those
are fixed, or excused with a written reason. So what could go wrong? A linter can be wrong too. Then one line in the code
excuses it, and that line has to say why. And until the next step starts the linters on every pull request, nothing
reminds us of them. If you say yes, we agree on the list, and our code starts out clean.

## Script

Setting: the list is in use, and a pull request has just been opened.

Actors: Narrator; Builder, who wrote the change; Linter, the program with our list; Owner, who reviews.

### Scene 1: A dropped error

**Builder:** The file is written, and the tests pass.

**Linter:** You asked for the file to be written. You never asked whether it was. Here is the line.

**Builder:** Then I will ask, and say so when it fails.

*An ignored error*

### Scene 2: The function that grew

**Narrator:** An old function gets one more case, as it has many times before.

**Linter:** This is now more than one can keep in mind. It was fine yesterday, and it isn't today.

**Builder:** Can't you look only at the lines I changed?

**Linter:** Then I would have missed it. I look at all of the code, every time. It takes seconds.

*A function that is too complex*

### Scene 3: A poor excuse

**Builder:** Here the linter is wrong. I have told it to be quiet.

**Linter:** You didn't say why.

**Builder:** The reader never wraps this error.

**Linter:** Good. Now the next one who comes by knows it too.

**Owner:** And I can disagree, since it is written down.

*An exemption that says too little. An exemption with a reason*

## Where the list applies

The list runs over all of the code and not only over what a pull request changes. Both were tried. With only the changed
lines, a function that was already there and grew from 37 to 47 was not reported, since the finding belongs to the
function's first line. The price is that today's 15 findings have to be dealt with first, and that a new version of
golangci-lint can find something in old code. The version is pinned, so that happens in the pull request that raises it.
