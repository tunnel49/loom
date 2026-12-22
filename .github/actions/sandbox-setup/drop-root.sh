#!/usr/bin/env bash
# Stops Docker and removes the runner user's sudo for the rest of the job, then runs the command it
# is given (docs/sandbox.md, "Inside the act job"). Reaching Docker is as good as root. How to start
# it: this folder's action.yaml.
set -euo pipefail

sudo systemctl stop docker.socket docker.service
# Last: everything above needs it.
sudo rm /etc/sudoers.d/runner

exec "$@"
