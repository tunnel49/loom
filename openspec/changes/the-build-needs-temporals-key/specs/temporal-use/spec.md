## ADDED Requirements

### Requirement: The report connects to Temporal only with a key, and encrypted
The report SHALL sign in to Temporal with a key. Without one, it SHALL fail before it connects. It SHALL connect only to a
server that encrypts the connection and whose certificate comes from an authority that the report trusts, which after a build
are the public ones. No setting SHALL switch the encryption or the check of the certificate off.

#### Scenario: The report has no key
- **WHEN** the report is started without a key for Temporal
- **THEN** it fails before anything connects to Temporal's address, and says that Temporal's key is missing

#### Scenario: A server that the report can't trust
- **WHEN** the server at Temporal's address shows a certificate from an authority that the report doesn't trust, or doesn't encrypt
- **THEN** the report fails and says why, and the server hasn't received the key
