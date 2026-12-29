## Summary

An agent that writes a design can't check today whether our tool for designs accepts it. The first to check is the pull request, and by then
the agent is gone. With this change, that tool is built into the image that every agent starts from. It works there without a network, and it is
the very same version that checks the pull request, down to each package it is made of. How does it stay the same? A test compares the two, and
fails when somebody updates one and forgets the other. So what could go wrong? The agent that builds this can't build an image where it works. So
the first real try is in the checks of its pull request, and it may take a second round. The image also gets bigger, and from now on it can only be
built for the kind of processor that our machines have. If you say yes, agents still notice nothing at first. They get the tool when a later pull
request switches them to the new image.
