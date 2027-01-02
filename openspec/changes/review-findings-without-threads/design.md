## Summary

When one of our reviewers finds a serious fault in a pull request, it opens a thread there, and the pull request can't be merged until somebody
has closed it. That is right for reviewers we trust. We want to try a new one that might do the work of three, and it shouldn't hold anything
up while we find out. With this Change, a reviewer can be set to only write down what it found. All of it stands in one comment, small notes
too, with the version that was reviewed, so it can be compared with what the others found.

Nothing looks different yet, since no reviewer is set that way. The new one comes separately.

There is a price. If the new reviewer is the only one to see a serious fault, nothing stops the merge, and the agent that fixes pull requests
isn't told. Somebody has to read the comment.
