## ADDED Requirements

### Requirement: A build connects to Temporal only with a key, and encrypted
A build's job SHALL sign in to Temporal with a key. Without one, it SHALL fail before it connects. It SHALL connect only to a
server that encrypts the connection and whose certificate comes from an authority that the job trusts, which for the form's
runs are the public ones. No setting SHALL switch the encryption or the check of the certificate off.

#### Scenario: Temporal's key is missing
- **WHEN** a build is started without a key for Temporal
- **THEN** the run fails before anything connects to Temporal's address, and its page says that Temporal's key is missing

#### Scenario: A server that the build can't trust
- **WHEN** the server at Temporal's address shows a certificate from an authority that the job doesn't trust, or doesn't encrypt
- **THEN** the run fails, its page says why, and the server hasn't received the key
