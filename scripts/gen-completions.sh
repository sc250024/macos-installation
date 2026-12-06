#!/usr/bin/env bash

[[ -n "${DEBUG}" ]] && set -o xtrace

set -o errexit
set -o nounset
set -o pipefail

scriptDir="$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"

pushd "${scriptDir}/../" > /dev/null
rm -rf completions
mkdir -p completions

for shell in bash zsh fish; do
  completionFile="completions/macos-install.${shell}"
  go run main.go completion "${shell}" > "${completionFile}"
done

popd > /dev/null
