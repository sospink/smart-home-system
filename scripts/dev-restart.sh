#!/usr/bin/env bash
set -euo pipefail

"$(cd "$(dirname "$0")" && pwd)/dev-down.sh"
"$(cd "$(dirname "$0")" && pwd)/dev-up.sh"
