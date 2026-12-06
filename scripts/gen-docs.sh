#!/usr/bin/env bash

[[ -n "${DEBUG}" ]] && set -o xtrace

set -o errexit
set -o nounset
set -o pipefail

gitRootDir="$(git rev-parse --show-toplevel)"

__cleanup() {
  echo "Cleaning up..."
  rm -f "${gitRootDir:?}"/gen-docs
}
trap __cleanup EXIT SIGINT SIGTERM

echo "Building documentation generator..."
pushd "${gitRootDir}" > /dev/null
go build -o gen-docs ./cmd/gen-docs

echo "Running documentation generator..."
"${gitRootDir}"/gen-docs

echo "Documentation generation complete! Check the docs/ directory for generated files."
popd > /dev/null
