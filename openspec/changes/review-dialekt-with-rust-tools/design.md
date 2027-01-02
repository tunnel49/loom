## Summary

Three reviewers look at every change that the factory makes to dialekt, our project in Rust. But they work with the tools for Go.
So they can read the code and can't try it, and when they guess wrong, a good change is held up. With this Change, each of them
gets Rust's tools and the packages that dialekt uses, and can run its tests and its linter. Are they asked anything new? No. They
get the same questions, on the same model, and there are still three of them. Nothing changes for our projects in Go. So what
could go wrong? When the packages can't be fetched, dialekt's change gets no review at all, where today it gets one without the
tools. The build's page then says why. The reviewers' Rust is also slightly older than the one that dialekt's own checks use, so
now and then the linter may say something else. And dialekt has a little Go code, which its reviewers can still read but no longer
run. If you say yes, you say yes to that, and to a second copy of each reviewer's instructions. A test makes sure that the copies
stay the same.
