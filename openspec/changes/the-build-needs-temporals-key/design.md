## Summary

The factory keeps track of its work in a service called Temporal, and it signs in there with a key. What happens today when
that key is missing? It knocks anyway, without a name and without encryption. That door was only left open for our own tests.
With this change, the factory stops at once and says that the key is missing. And the tests? They bring a key of their own,
and a small helper that speaks encrypted, so they take the same way as the real thing. So what could go wrong? If the factory
trusted the wrong certificates, no build could start, and we would see that with the very first one. If you say yes, there is
one way in, for tests and for real work alike.

## Script

Setting: a build is about to start.

Actors: Narrator; Builder, the job that runs a build; Temporal, which keeps track of it; Stranger, a server that only claims to
be Temporal.

### Scene 1: Today, without a key

**Builder:** I have no key. Then this must be a test. I'll go in without one.

**Narrator:** But it was no test. The key was lost on the way, and nobody says so.

### Scene 2: From now on

**Builder:** Temporal's key is missing. I stop here.

**Narrator:** It hasn't called anyone yet. Whoever opens the page knows what to look for.

*Temporal's key is missing, The report has no key*

### Scene 3: The wrong server

**Stranger:** I am Temporal. Give me your key.

**Builder:** Nobody I trust has signed your certificate. You don't get it.

*A server that the build can't trust, A server that the report can't trust*

### Scene 4: A test

**Narrator:** In a test, Temporal is a small server on the same machine, and it can't encrypt. So the test puts a helper in front
of it, with a certificate of its own, and tells the builder to trust that one.

**Builder:** I have a key, and I trust the certificate. In I go.

**Narrator:** The builder can't tell that it is a test. That is the point.

## Choices

- **The trusted authorities are handed in, and there is no switch for encryption.** A switch would be less work for the tests,
  but one wrong setting in production would then send the real key unencrypted.
- **The commands name the public authorities.** Go uses them by itself when it is given none, but then a missing value would
  mean "this is production".
