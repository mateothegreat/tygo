#!/usr/bin/env bash
# Generates examples/camelcase/index.ts from recipe.go using examples/camelcase/config.yaml.
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/../.." && pwd)"

cd "$repo_root"
go run . generate --config "$script_dir/config.yaml"
echo "Wrote $script_dir/index.ts"
