#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# SPDX-FileCopyrightText: 2026 The Linux Foundation

# Copies the build-metadata binary out of a built image and runs it on
# this repository, as the action will run it: on the runner, not in a
# container. Fails unless the binary is static and reports this
# repository as a Go module.
#
# Usage: bash .github/scripts/image-smoke-test.sh [image]
#
# With no argument it tests the first image in $IMAGES, the JSON list
# of built tags the docker-workflows lanes pass to their test_command.
# Run it from the repository root.

set -euo pipefail

image="${1:-}"
if [ -z "${image}" ]; then
  image="$(jq -r '.[0] // empty' <<< "${IMAGES:-[]}")"
fi
if [ -z "${image}" ]; then
  echo "::error::No image to test: pass one, or set IMAGES"
  exit 1
fi

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

container="$(docker create "${image}")"
docker cp "${container}:/build-metadata" "${work}/build-metadata"
docker rm "${container}" > /dev/null

description="$(file --brief "${work}/build-metadata")"
echo "${image}: ${description}"
if [[ "${description}" != *'statically linked'* ]]; then
  echo "::error::${image} does not hold a static binary"
  exit 1
fi

outputs="${work}/outputs"
: > "${outputs}"
# GITHUB_ACTIONS selects the binary's Actions mode, in which it writes
# the outputs file
GITHUB_ACTIONS='true' GITHUB_OUTPUT="${outputs}" \
  GITHUB_STEP_SUMMARY=/dev/null \
  INPUT_PATH_PREFIX='.' INPUT_INCLUDE_ENVIRONMENT='false' \
  INPUT_ARTIFACT_UPLOAD='false' "${work}/build-metadata"

# An output is written as a name, its value and a delimiter, on three
# lines
read_output() {
  grep --after-context=1 "^${1}<<" "${outputs}" | sed -n '2p'
}
project_type="$(read_output project_type)"
success="$(read_output success)"
echo "project_type=${project_type} success=${success}"
if [ "${project_type}" != 'go-module' ] || [ "${success}" != 'true' ]; then
  echo "::error::the binary from ${image} did not report this repository" \
    "as a Go module"
  exit 1
fi
