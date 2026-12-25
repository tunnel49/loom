## MODIFIED Requirements

### Requirement: Complete isolation unless the definition names an opening
A step SHALL start from complete isolation: nothing readable, no network and no credential. An agent step adds only the
model proxy. Every other opening SHALL be named in the definition, and one that a definition can't name SHALL be
refused, as SHALL any setting that doesn't exist.

#### Scenario: A general loosening
- **WHEN** a definition asks for something that is not a named opening (network on, any writable path, an added capability, a credential in the container)
- **THEN** the definition is rejected before any job runs

#### Scenario: A setting that doesn't exist
- **WHEN** the prepare job runs for a step whose definition holds `scratch: 4G`, or `proxies: [packages]`
- **THEN** the job fails, its log names that setting, and nothing is uploaded
