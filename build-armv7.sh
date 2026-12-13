#!/usr/bin/env bash
# Builds the armv7 binary via the shared QEMU-emulated build environment
# (~/.local/share/armv7-builder), instead of a machine-specific cross
# toolchain. First run per project downloads dependencies (several
# minutes); after that, Go's build cache (persisted in a podman volume)
# makes rebuilds after code changes take well under a minute.
set -euo pipefail
REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec "$HOME/.local/share/armv7-builder/build.sh" "$REPO_DIR" "./cmd/searchboar" "searchboar-armv7"
