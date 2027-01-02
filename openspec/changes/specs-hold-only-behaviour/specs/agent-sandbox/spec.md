## REMOVED Requirements

### Requirement: The image has the OpenSpec that ci runs
**Reason**: Pinned versions aren't something that a user of loom can observe.
**Migration**: None. What checks it stays.

### Requirement: The image holds the pinned jq
**Reason**: Pinned versions aren't something that a user of loom can observe.
**Migration**: None. What checks it stays.

### Requirement: The image holds Temporal's server
**Reason**: It says what is in the image, and the server is there only for loom's own tests.
**Migration**: None. What checks it stays.

### Requirement: The image has the Temporal that ci runs
**Reason**: Pinned versions aren't something that a user of loom can observe.
**Migration**: None. What checks it stays.

### Requirement: The image for Rust has the Rust that loom pins
**Reason**: Pinned versions aren't something that a user of loom can observe.
**Migration**: None. What checks it stays.

### Requirement: The agent's image has the golangci-lint that loom's list names
**Reason**: It is about a pinned version and loom's own tests, which a user of loom can't observe.
**Migration**: None. What checks it stays.
