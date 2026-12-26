## ADDED Requirements

### Requirement: The agent can run OpenTofu
The agent SHALL be able to run OpenTofu in its own container, at the version that tackler pins, with no network. The
providers that tackler's stages use SHALL be there at the versions tackler pins. A file whose SHA-256 isn't the one
loom names SHALL fail the image's build.

#### Scenario: The agent checks an OpenTofu configuration
- **WHEN** the agent runs `tofu init` and then `tofu validate` in its workspace, on a configuration with a resource from each of `hashicorp/google` 8.12.0, `hashicorp/random` 3.9.1 and `temporalio/temporalcloud` 1.13.0
- **THEN** both succeed with no network, and the agent gets their output

#### Scenario: A provider that the image doesn't have
- **WHEN** the agent runs `tofu init` on a configuration that needs another version of one of the providers
- **THEN** it fails, and OpenTofu's own message names the provider and the version
