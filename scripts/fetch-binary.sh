#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# SPDX-FileCopyrightText: 2026 The Linux Foundation

# Fetches the build-metadata binary that the release of this action's
# commit published, so that the action need not compile it.
#
# The caller pins the action to a commit, and the runner downloads it
# to a directory named after that commit: ACTION_PATH ends
# .../lfreleng-actions/build-metadata-action/<commit>. The script finds
# the release tag on that commit, verifies that the image of that
# release was built by the organisation's release lane from that very
# commit, then downloads the binary for this runner's architecture,
# checking each digest on the way from the verified index to the
# binary's layer.
#
# On success it writes binary=<path> to GITHUB_OUTPUT. Whenever any of
# that cannot happen (not a Linux runner, a commit that is no release,
# no token, a tool or the network missing) it writes nothing and exits
# 0, and the action compiles the binary instead, as it always has. A
# verification that fails is a warning: the image is not used.
#
# Environment: ACTION_PATH, RUNNER_OS, RUNNER_ARCH, RUNNER_TEMP,
# GH_TOKEN, GITHUB_OUTPUT.

set -uo pipefail

readonly REPOSITORY='lfreleng-actions/build-metadata-action'
readonly IMAGE="ghcr.io/${REPOSITORY}"
readonly SIGNER='lfreleng-actions/docker-workflows/.github/workflows/build-test-release.yaml'

fall_back() {
  echo "Compiling the binary: $*"
  exit 0
}

distrust() {
  echo "::warning::Not using the published binary: $*"
  fall_back "the published binary failed verification"
}

[ "${RUNNER_OS:-}" = 'Linux' ] || fall_back "not a Linux runner"
case "${RUNNER_ARCH:-}" in
  X64) arch='amd64' ;;
  ARM64) arch='arm64' ;;
  *) fall_back "no published binary for runner architecture '${RUNNER_ARCH:-}'" ;;
esac
for tool in curl git gh jq sha256sum tar; do
  command -v "${tool}" > /dev/null 2>&1 || fall_back "'${tool}' is not available"
done
[ -n "${GH_TOKEN:-}" ] || fall_back "no token to verify the published binary with"

# .../_actions/<owner>/<repository>/<ref>
ref="$(basename "${ACTION_PATH:-}")"
owner_repository="$(basename "$(dirname "$(dirname "${ACTION_PATH:-}")")")/$(basename "$(dirname "${ACTION_PATH:-}")")"
[ "${owner_repository}" = "${REPOSITORY}" ] ||
  fall_back "the action did not run as ${REPOSITORY} pinned to a commit"
[[ "${ref}" =~ ^[0-9a-f]{40}$ ]] ||
  fall_back "the action is not pinned to a commit ('${ref}')"
commit="${ref}"

# The release tag on this commit. An annotated tag lists twice, the
# second time peeled to its commit as refs/tags/<tag>^{}.
tags="$(timeout 30 git ls-remote --tags "https://github.com/${REPOSITORY}.git" 2> /dev/null)" ||
  fall_back "cannot list the action's release tags"
tag="$(awk -v commit="${commit}" '$1 == commit { sub("refs/tags/", "", $2); sub("\\^\\{\\}$", "", $2); print $2 }' <<< "${tags}" |
  grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n 1)"
[ -n "${tag}" ] || fall_back "commit ${commit} is no release"
version="${tag#v}"

registry() {  # registry <path> <accept> <output file>; prints the digest header
  curl --fail --silent --show-error --location --max-time 60 \
    --header "Authorization: Bearer ${registry_token}" \
    --header "Accept: $2" --dump-header "$3.headers" --output "$3" \
    "https://ghcr.io/v2/${REPOSITORY}/$1"
}
work="$(mktemp -d "${RUNNER_TEMP:-/tmp}/build-metadata-fetch.XXXXXX")" ||
  fall_back "cannot create a temporary directory"
[ -n "${work}" ] || fall_back "cannot create a temporary directory"
registry_token="$(curl --fail --silent --max-time 30 \
  "https://ghcr.io/token?scope=repository:${REPOSITORY}:pull" | jq -r '.token // empty')" ||
  fall_back "cannot reach ${IMAGE}"
[ -n "${registry_token}" ] || fall_back "cannot reach ${IMAGE}"

readonly INDEX_TYPE='application/vnd.oci.image.index.v1+json'
readonly MANIFEST_TYPE='application/vnd.oci.image.manifest.v1+json'
registry "manifests/${version}" "${INDEX_TYPE}" "${work}/index.json" 2> /dev/null ||
  fall_back "release ${tag} published no image"
index_digest="sha256:$(sha256sum "${work}/index.json" | cut -d' ' -f1)"

# The release lane attests the index and pushes the attestation to the
# registry beside it, which is where it is read from: no call to the
# attestations API, so the caller's token scopes do not matter.
# Verification binds the index to this repository, release tag, lane's
# workflow on a GitHub-hosted runner, and the very commit this action
# runs from.
if ! timeout 120 gh attestation verify "oci://${IMAGE}@${index_digest}" \
  --repo "${REPOSITORY}" --source-ref "refs/tags/${tag}" \
  --signer-workflow "${SIGNER}" --source-digest "${commit}" \
  --deny-self-hosted-runners --bundle-from-oci \
  > "${work}/verify.log" 2>&1; then
  sed 's/^/  /' "${work}/verify.log"
  distrust "${IMAGE}@${index_digest} has no attestation from ${SIGNER} for commit ${commit}"
fi
echo "Verified ${IMAGE}@${index_digest}: built by the release lane from ${commit} (${tag})"

# From the verified index to the binary, every document and the layer
# are fetched by digest and their content checked against it
manifest_digest="$(jq -r --arg arch "${arch}" '[.manifests[]
  | select(.platform.os == "linux" and .platform.architecture == $arch)
  | .digest] | if length == 1 then .[0] else empty end' "${work}/index.json")"
[ -n "${manifest_digest}" ] || distrust "the index holds no single linux/${arch} image"
registry "manifests/${manifest_digest}" "${MANIFEST_TYPE}" "${work}/manifest.json" ||
  fall_back "cannot fetch the linux/${arch} manifest"
[ "sha256:$(sha256sum "${work}/manifest.json" | cut -d' ' -f1)" = "${manifest_digest}" ] ||
  distrust "the linux/${arch} manifest does not match its digest"
layer_digest="$(jq -r 'if (.layers | length) == 1 then .layers[0].digest else empty end' "${work}/manifest.json")"
[ -n "${layer_digest}" ] || distrust "the linux/${arch} image does not hold one layer"
registry "blobs/${layer_digest}" 'application/octet-stream' "${work}/layer.tar.gz" ||
  fall_back "cannot fetch the binary's layer"
[ "sha256:$(sha256sum "${work}/layer.tar.gz" | cut -d' ' -f1)" = "${layer_digest}" ] ||
  distrust "the layer does not match its digest"

mkdir -p "${work}/bin"
tar -xzf "${work}/layer.tar.gz" -C "${work}/bin" build-metadata 2> /dev/null ||
  distrust "the layer holds no build-metadata binary"
chmod 0755 "${work}/bin/build-metadata"
echo "binary=${work}/bin/build-metadata" >> "${GITHUB_OUTPUT}"
echo "Using the published linux/${arch} binary of ${tag}"
