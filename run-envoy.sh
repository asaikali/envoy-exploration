#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

exec envoy -c "${SCRIPT_DIR}/envoy.yaml" --log-level info
