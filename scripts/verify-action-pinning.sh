#!/usr/bin/env bash

[[ -n "${DEBUG}" ]] && set -o xtrace

set -o errexit
set -o nounset
set -o pipefail

# This script enforces that every `uses:` reference in the workflow files is pinned to a full
# 40-character commit SHA. Tags and branches are mutable, so an upstream compromise would silently
# flow into this repository's pipelines.

gitRootDir="$(git rev-parse --show-toplevel)"
cd "${gitRootDir}"

readonly workflowDir=".github/workflows"

if [[ ! -d "${workflowDir}" ]]; then
  echo "❌ Directory ${workflowDir} was not found in ${gitRootDir}."
  exit 1
fi

unpinned=""

while IFS= read -r reference; do
  # Local actions (./path) and container images (docker://) are not SHA-pinnable references.
  if [[ "${reference#*uses:}" =~ ^[[:space:]]*[\'\"]?(\./|docker://) ]]; then
    continue
  fi

  if [[ ! "${reference}" =~ @[0-9a-f]{40}([\'\"]?([[:space:]]*(#.*)?)?)$ ]]; then
    unpinned+="${reference}"$'\n'
  fi
done < <(grep -rniE '^[[:space:]]*-?[[:space:]]*uses:' "${workflowDir}" || true)

if [[ -n "${unpinned}" ]]; then
  echo "❌ Found workflow references that are not pinned to a full commit SHA:"
  echo ""
  echo "${unpinned}"
  echo "Pin each reference to a 40-character commit SHA and keep the version as a trailing comment, e.g.:"
  echo "  uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1"
  exit 1
fi

echo "✅ All workflow references in ${workflowDir} are pinned to full commit SHAs"
