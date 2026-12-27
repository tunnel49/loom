## Summary

We want a build to stop with a clear message when its key for Temporal is missing. Temporal is the service that keeps track of
the factory's work. What happens today without the key? The build tries to connect anyway, without signing in and without
encryption. That way exists only for our tests. With this change it is gone. A build without the key stops at once and says
what is missing. And the tests? They get a key of their own, and connect with encryption as a real build does. So what could go
wrong? If the build trusted the wrong certificates, no build could start, and the first one would show it. If you say yes, there
is one way to connect to Temporal, in tests and in production.

## Script

Setting: a build is about to start.

Actors: Narrator; Build, the job that runs a build.

### Scene 1: The key is missing

**Build:** Temporal's key is missing. I stop here.

**Narrator:** The run page says that too. Until now, the build would have tried without the key, and shown whatever error came
of it.

*Temporal's key is missing, The report has no key*

### Scene 2: Another server answers

**Narrator:** The build connects to an address where another server answers, and none of the authorities that the build trusts
has signed its certificate.

**Build:** I end the connection, and send no key.

*A server that the build can't trust, A server that the report can't trust*

## Choices

- **The trusted authorities are handed in, and there is no switch for encryption.** A switch would be less work for the tests,
  but one wrong setting in production would then send the real key unencrypted.
- **The commands name the public authorities.** Go uses them by itself when it is given none, but then a missing value would
  mean "this is production".
