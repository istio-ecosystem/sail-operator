#!/bin/bash

# Copyright Istio Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

set -euo pipefail

SLEEP_TIME=10
VERSIONS_YAML_DIR=${VERSIONS_YAML_DIR:-"pkg/istioversion"}
VERSIONS_YAML_FILE=${VERSIONS_YAML_FILE:-"versions.yaml"}
VERSIONS_YAML_PATH=${VERSIONS_YAML_DIR}/${VERSIONS_YAML_FILE}

# The Istio branch this branch tracks: "master" on main, "release-X.Y" on release branches.
# Detect from git when the caller (e.g. plain `make update-istio`) does not export UPDATE_BRANCH.
CURRENT_BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || true)
if [[ "${CURRENT_BRANCH}" =~ ^release-[0-9]+\.[0-9]+$ ]]; then
  DEFAULT_UPDATE_BRANCH="${CURRENT_BRANCH}"
else
  DEFAULT_UPDATE_BRANCH="master"
fi
UPDATE_BRANCH=${UPDATE_BRANCH:-${DEFAULT_UPDATE_BRANCH}}

SED_CMD="sed"
if [[ "$(uname)" == "Darwin" ]]; then
  SED_CMD="gsed"
fi

# True for sail-operator release-X.Y branches (not local suffixes like release-1.31-backport).
function is_release_branch() {
    [[ "${1}" =~ ^release-[0-9]+\.[0-9]+$ ]]
}

# True for Istio pre-releases (alpha/beta/rc), e.g. 1.32.0-alpha.0 or v1.32.0-rc.1.
function is_prerelease() {
    [[ "${1}" == *-* ]]
}

# Print the versions.yaml entry for the given Istio release (e.g. 1.22.5)
function version_entry() {
    # we want to add the istiod-remote chart only for 1.23
    istiod_remote_line=""
    if [[ ${1} == 1.23.* ]]
    then
      istiod_remote_line="\"https://blob.istio.io/istio-release/charts/istiod-remote-${1}.tgz\","
    fi
    cat <<-END
{
  "name": "v${1}",
  "version": "${1}",
  "repo": "https://github.com/istio/istio",
  "commit": "${1}",
  "charts": [
    "https://blob.istio.io/istio-release/charts/base-${1}.tgz",
    "https://blob.istio.io/istio-release/charts/istiod-${1}.tgz",
    ${istiod_remote_line}
    "https://blob.istio.io/istio-release/charts/gateway-${1}.tgz",
    "https://blob.istio.io/istio-release/charts/cni-${1}.tgz",
    "https://blob.istio.io/istio-release/charts/ztunnel-${1}.tgz"
    ]
}
END
}

# Add a new entry in versions.yaml file.
# First argument is the new version (e.g. 1.22.5)
# Second argument is the old version (e.g. 1.22.4)
#
# The new entry will be placed immediately before the old one
function add_stable_version() {
    echo "Adding new stable version: ${1}"
    template=$(version_entry "${1}")

    # Insert the new key above the old one (https://stackoverflow.com/questions/74368503/is-it-possible-to-insert-an-element-into-a-middle-of-array-in-yaml-using-yq)
    # shellcheck disable=SC2016
    yq -i '.versions |=  (
        (.[] | select(.name == "v'"${2}"'") | key) as $pos |
        .[:$pos] +
        ['"${template}"'] +
        .[$pos:])' "${VERSIONS_YAML_PATH}"
}

function update_alias() {
    local name="${1}"
    local ref="${2}"
    echo "Updating alias ${name} to point to ${ref}"
    yq eval "( .versions[] | select(.name == \"${name}\").ref ) = \"${ref}\"" -i "${VERSIONS_YAML_PATH}"
}

# Given an input with potentially several major.minor versions, list only the latest one
# e.g.: For the input below:
#   1.23.0
#   1.22.1
#   1.22.0
#   1.21.1
#   1.21.0
#
# Output is:
#   1.23.0
#   1.22.1
#   1.21.1
function list_only_latest() {
    local current tmp=""
    while read -r input; do
        IFS="." read -r -a version <<< "${input}"
        if [ "${#version[@]}" -lt "3" ]; then
          continue
        fi
        current="${version[0]}.${version[1]}"
        if [[ "${current}" != "${tmp}" ]]; then
            echo "${input}"
            tmp=${current}
        fi
    done
}

function add_changelog_entry() {
    local versions=("$@")
    if [[ ${#versions[@]} -eq 0 ]]; then
        return
    fi

    local changelog_dir="${VERSIONS_YAML_DIR}/../../changelog"
    if [[ ! -d "$changelog_dir" ]]; then
        return
    fi

    # Format: "1.30.1, 1.29.4 and 1.28.8" (comma-separated with "and" before last)
    local formatted=""
    if [[ ${#versions[@]} -eq 1 ]]; then
        formatted="${versions[0]}"
    elif [[ ${#versions[@]} -eq 2 ]]; then
        formatted="${versions[0]} and ${versions[1]}"
    else
        formatted=$(printf '%s, ' "${versions[@]:0:${#versions[@]}-1}")
        formatted="${formatted%, } and ${versions[${#versions[@]}-1]}"
    fi

    local fragment="${changelog_dir}/add-istio-${versions[0]}.yaml"
    cat > "$fragment" <<EOF
category: added
title: Add support for Istio ${formatted}
EOF
}

function get_all_releases() {
    local page=1 response release_count
    while true; do
        if ! response=$(curl --fail-with-body -sSL "https://api.github.com/repos/istio/istio/releases?per_page=100&page=${page}"); then
            printf 'Failed to fetch GitHub releases on page %s: %s\n' "${page}" "${response}" >&2
            return 1
        fi
        if ! jq -e 'type == "array"' >/dev/null <<< "${response}"; then
            printf 'GitHub returned an invalid releases response on page %s: %s\n' "${page}" "${response}" >&2
            return 1
        fi

        jq -r '.[].tag_name' <<< "${response}"
        release_count=$(jq 'length' <<< "${response}")
        if (( release_count < 100 )); then
            break
        fi
        ((page += 1))
    done
}

# Print the latest release (including pre-releases) for the given major.minor (e.g. 1.32).
# GitHub lists releases newest first, so a stable release supersedes the pre-releases before it.
function latest_release() {
    grep -m1 -E "^${1//./\\.}\.[0-9]+(-(alpha|beta|rc)\.[0-9]+)?$" <<< "${all_releases}" || true
}

# Move a minor's vX.Y-latest alias and its referenced entry to the top of versions.yaml.
# Used when a pre-release minor graduates to GA so it becomes the operator default.
function promote_minor_to_top() {
    local minor="${1}"
    local alias_name="v${minor}-latest"
    local ref first
    ref=$(yq -r ".versions[] | select(.name == \"${alias_name}\") | .ref // \"\"" "${VERSIONS_YAML_PATH}")
    if [[ -z "${ref}" ]]; then
        return
    fi
    first=$(yq -r '.versions[0].name' "${VERSIONS_YAML_PATH}")
    if [[ "${first}" == "${alias_name}" ]]; then
        return
    fi
    echo "Promoting ${alias_name} (${ref}) to top of versions.yaml"
    # shellcheck disable=SC2016
    yq -i '.versions |= (
        ([.[] | select(.name == "'"${alias_name}"'" or .name == "'"${ref}"'")]) as $block |
        ([.[] | select(.name != "'"${alias_name}"'" and .name != "'"${ref}"'")]) as $rest |
        $block + $rest
      )' "${VERSIONS_YAML_PATH}"
}

# Insert alias + version entry immediately before the given anchor name in versions.yaml.
function insert_versions_before() {
    local anchor="${1}"
    local alias_json="${2}"
    local entry_json="${3}"
    # shellcheck disable=SC2016
    yq -i '.versions |= (
        (.[] | select(.name == "'"${anchor}"'") | key) as $pos |
        .[:$pos] +
        ['"${alias_json}"', '"${entry_json}"'] +
        .[$pos:])' "${VERSIONS_YAML_PATH}"
}

# Add the newest Istio minor as soon as its first (pre-)release is published.
# Pre-releases go below the current stable minor so they do not become the operator
# default or break docs. They are promoted to the top at GA. Only main adds minors.
function add_new_minor() {
    local minor version anchor alias_json entry_json
    if is_release_branch "${UPDATE_BRANCH}"; then
        return
    fi
    minor=$(grep -oE '^[0-9]+\.[0-9]+' <<< "${all_releases}" | sort -V | tail -n 1)
    if yq -e ".versions[] | select(.name == \"v${minor}-latest\")" "${VERSIONS_YAML_PATH}" >/dev/null 2>&1; then
        return
    fi
    version=$(latest_release "${minor}")
    if [[ -z "${version}" ]]; then
        return
    fi

    echo "Adding new minor version: ${version}"
    alias_json='{"name": "v'"${minor}"'-latest", "ref": "v'"${version}"'"}'
    entry_json=$(version_entry "${version}")
    if is_prerelease "${version}"; then
        # Keep the current stable minor at versions[0]; insert before the next -latest/master.
        anchor=$(yq -r '[.versions[].name | select(test("-latest$") or . == "master")][1] // "master"' "${VERSIONS_YAML_PATH}")
        echo "Inserting pre-release minor below current stable (before ${anchor})"
        insert_versions_before "${anchor}" "${alias_json}" "${entry_json}"
    else
        yq -i '.versions = ['"${alias_json}"', '"${entry_json}"'] + .versions' "${VERSIONS_YAML_PATH}"
    fi
    "${SED_CMD}" -i -E "s|^(MIRROR_ISTIO_MINORS \?= .*)|\1 ${minor}|" Makefile.core.mk
    new_versions+=("${version}")
}

function update_stable() {
    all_releases=$(get_all_releases)
    new_versions=()
    add_new_minor
    # dev builds (entries with a branch) are handled by update_prerelease
    supported_versions=$(yq '.versions[] | select(.branch == null) | .name' "${VERSIONS_YAML_PATH}" | list_only_latest)
    # For each supported version, look for a greater version in the all_releases list
    for version in ${supported_versions}; do
        version="${version:1}" # remove 'v' prefix, e.g. v1.21.0 => 1.21.0
        IFS="." read -r -a version_array <<< "${version}" # split version into an array for major, minor and patch
        latest_release=$(latest_release "${version_array[0]}.${version_array[1]}")
        if [[ -n "${latest_release}" && "${version}" != "${latest_release}" ]]; then
            add_stable_version "${latest_release}" "${version}"
            update_alias "v${version_array[0]}.${version_array[1]}-latest" "v${latest_release}"
            # pre-releases are only kept until the next release of their minor
            if is_prerelease "${version}"; then
                yq -i 'del(.versions[] | select(.name == "v'"${version}"'"))' "${VERSIONS_YAML_PATH}"
                # Graduating alpha/beta/rc -> GA: move this minor to the top so it
                # becomes the operator default and docs target.
                if ! is_prerelease "${latest_release}"; then
                    promote_minor_to_top "${version_array[0]}.${version_array[1]}"
                fi
            fi
            new_versions+=("${latest_release}")
        fi
    done
    add_changelog_entry "${new_versions[@]}"
}

function update_prerelease() {
    # get only dev versions containing commit hash and ignore official alpha/beta builds handled manually currently
    VERSION_CURRENT=$(yq '.versions[] | select(.name | test("^v?[0-9]+\\.[0-9]+\\.[0-9]+.*\\.[0-9a-f]{8}$")) | .name' "${VERSIONS_YAML_PATH}")
    COMMIT=$(yq '.versions[] | select(.name == '\""${VERSION_CURRENT}"\"') | "git ls-remote --heads " + .repo + ".git " + .branch + " | cut -f 1"' "${VERSIONS_YAML_PATH}" | sh)
    CURRENT=$(yq '.versions[] | select(.name == '\""${VERSION_CURRENT}"\"') | .commit' "${VERSIONS_YAML_PATH}")

    if [ "${COMMIT}" == "${CURRENT}" ]; then
        echo "${VERSIONS_YAML_PATH} is already up-to-date with latest commit ${COMMIT}."
        return
    fi

    echo Updating "${VERSION_CURRENT}" to commit "${COMMIT}"
    echo "Verifying the artifacts are available, this might take a while - you can abort the wait with CTRL+C"

    URL="https://blob.istio.io/istio-build/dev/${COMMIT}"
    until curl --output /dev/null --silent --head --fail --location "${URL}"; do
        echo -n '.'
        sleep ${SLEEP_TIME}
    done
    echo

    full_version=$(curl -sSfL "${URL}")
    IFS="." read -r -a version_array <<< "${full_version}" # split version into an array for major, minor and patch
    commit_short=${version_array[3]:0:8} # cutoff commit at 8 chars
    VERSION=${version_array[0]}.${version_array[1]}.${version_array[2]}.${commit_short}
    echo New version: "${VERSION}"

    yq -i '
        (.versions[] | select(.name == "'"${VERSION_CURRENT}"'") | .version) = "'"${full_version}"'" |
        (.versions[] | select(.name == "'"${VERSION_CURRENT}"'") | .commit) = "'"${COMMIT}"'" |
        (.versions[] | select(.name == "'"${VERSION_CURRENT}"'") | .charts) = [
            "https://blob.istio.io/istio-build/dev/'"${full_version}"'/helm/base-'"${full_version}"'.tgz",
            "https://blob.istio.io/istio-build/dev/'"${full_version}"'/helm/cni-'"${full_version}"'.tgz",
            "https://blob.istio.io/istio-build/dev/'"${full_version}"'/helm/gateway-'"${full_version}"'.tgz",
            "https://blob.istio.io/istio-build/dev/'"${full_version}"'/helm/istiod-'"${full_version}"'.tgz",
            "https://blob.istio.io/istio-build/dev/'"${full_version}"'/helm/ztunnel-'"${full_version}"'.tgz"
        ] |
        (.versions[] | select(.name == "'"${VERSION_CURRENT}"'") | .name) = "'"v${VERSION}"'"' "${VERSIONS_YAML_PATH}"
    update_alias "master" "v${VERSION}"
}

update_stable
update_prerelease
