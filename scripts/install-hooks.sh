#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

chmod +x .githooks/* scripts/*.sh
git config core.hooksPath .githooks
echo "Git hooks installed (core.hooksPath=$(git config --get core.hooksPath))."
