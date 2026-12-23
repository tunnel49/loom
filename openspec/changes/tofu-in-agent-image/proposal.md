## Why

The agent's image has no OpenTofu. So the agent can change tackler's stages in `tofu/` and can't run their tests, which
need it.

Task: [loom#458](https://github.com/tunnel49/loom/issues/458), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The agent's image holds OpenTofu and the providers that tackler's stages use, at tackler's versions. `tofu init` finds the
  providers there, with no network.

All are for linux_amd64, which the act job runs on, and each file is checked against its SHA-256:

| What | Version | SHA-256 |
|---|---|---|
| `tofu_1.13.11_linux_amd64.tar.gz`, from `https://github.com/opentofu/opentofu/releases/download/v1.13.11/` | 1.13.11 | `a1a6709a90d0e83a8ad8108df9a1aeec7e9d33127670e5a4ccbe244125a79e44` |
| `terraform-provider-google_8.12.0_linux_amd64.zip`, `hashicorp/google` | 8.12.0 | `3d9eee56fd44148a429baee37fb6f631f5cba86b1c2f3072da9bcc2d75f7eb5c` |
| `terraform-provider-random_3.9.1_linux_amd64.zip`, `hashicorp/random` | 3.9.1 | `624fb6ed552abc34a5aaac41e76a373da65ac08e524b09b672f29c60e6ac896a` |
| `terraform-provider-temporalcloud_1.13.0_linux_amd64.zip`, `temporalio/temporalcloud` | 1.13.0 | `660bcfa306d9ed0c3b56bd5c1df248308c0395d63e6e317ad0cb183a4adc08d1` |

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The agent can run OpenTofu".

## Impact

- `images/agent/`, a test beside those of the image in `internal/container`, and `docs/sandbox.md`.
- `tofu providers mirror -platform=linux_amd64 <folder>`, run beside a `.tf` file that requires the three providers at
  these exact versions, downloads the zip files into `<folder>/registry.opentofu.org/<owner>/<name>/`. Tried 2026-12-23 with
  these versions: 55 MB, and the zip files have the hashes above. Tackler's lock files hold the same hashes.
- OpenTofu reads its settings from the file that `TF_CLI_CONFIG_FILE` names. With these settings, and `<folder>` as the
  path, tackler's tests found the providers. Some of those tests read the file themselves and need `path` right before `include`:

  ```hcl
  provider_installation {
    filesystem_mirror {
      path    = "<folder>"
      include = ["registry.opentofu.org/*/*"]
    }
    direct {
      exclude = ["registry.opentofu.org/*/*"]
    }
  }
  ```

- The agent runs as uid 64000 with a read-only image, so all of it has to be readable to everyone.
- The sandbox has neither Podman nor a network, so the agent can't build the image. Its test skips itself there, as the
  image's other tests do, and ci runs it.
- The image grows by about 170 MB.
- Merging this publishes the new image. The step uses it once a second pull request, by hand, changes the pin in
  `config/sandbox/agent-image`.
- When tackler moves to another version of OpenTofu or a provider, its tests find none in the sandbox until the image has it
  too. ci still runs them.
- The tests also need the room that the change `room-for-tackler-tests` gives. `/tmp` is enough as it is: with
  this OpenTofu and mirror, all of tackler's tests passed with no network, and took about 700 MB there.
