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

SLEEP_TIME=${SLEEP_TIME:-10}
VERSIONS_YAML_DIR=${VERSIONS_YAML_DIR:-"pkg/istioversion"}
VERSIONS_YAML_FILE=${VERSIONS_YAML_FILE:-"versions.yaml"}
VERSIONS_YAML_PATH=${VERSIONS_YAML_PATH:-"${VERSIONS_YAML_DIR}/${VERSIONS_YAML_FILE}"}
# When true, print planned changes and leave versions.yaml untouched.
DRY_RUN=${DRY_RUN:-false}
# Optional newline-separated list of Istio release tags (for tests or offline dry-runs).
ISTIO_RELEASES_FILE=${ISTIO_RELEASES_FILE:-}
# When true, skip HTTP checks that charts are published (useful offline).
SKIP_CHART_CHECK=${SKIP_CHART_CHECK:-false}
MAKEFILE_PATH=${MAKEFILE_PATH:-"Makefile.core.mk"}

function is_prerelease_tag() {
    [[ "${1}" =~ ^[0-9]+\.[0-9]+\.[0-9]+-(alpha|beta|rc)\.[0-9]+$ ]]
}

function is_stable_tag() {
    [[ "${1}" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
}

function minor_of() {
    local version="${1#v}"
    echo "${version}" | cut -d. -f1,2
}

function chart_base_url() {
    echo "https://blob.istio.io/istio-release/charts"
}

function charts_available() {
    local version="${1}"
    if [[ "${SKIP_CHART_CHECK}" == "true" ]]; then
        return 0
    fi

    local url
    url="$(chart_base_url)/base-${version}.tgz"
    local code
    code=$(curl --output /dev/null --silent --head --location --write-out '%{http_code}' "${url}" || true)
    if [[ "${code}" == "200" ]]; then
        return 0
    fi
    if [[ "${code}" == "404" ]]; then
        echo "Charts for ${version} not published yet (${url} -> ${code}); skipping for now." >&2
        return 1
    fi
    # Network / proxy / transient errors: do not block automation forever.
    echo "Warning: could not verify charts for ${version} (HTTP ${code:-unknown}); proceeding anyway." >&2
    return 0
}

function version_entry_json() {
    local version="${1}"
    # we want to add the istiod-remote chart only for 1.23
    local istiod_remote_line=""
    if [[ ${version} == 1.23.* ]]; then
        istiod_remote_line="\"$(chart_base_url)/istiod-remote-${version}.tgz\","
    fi
    cat <<-END
{
  "name": "v${version}",
  "version": "${version}",
  "repo": "https://github.com/istio/istio",
  "commit": "${version}",
  "charts": [
    "$(chart_base_url)/base-${version}.tgz",
    "$(chart_base_url)/istiod-${version}.tgz",
    ${istiod_remote_line}
    "$(chart_base_url)/gateway-${version}.tgz",
    "$(chart_base_url)/cni-${version}.tgz",
    "$(chart_base_url)/ztunnel-${version}.tgz"
  ]
}
END
}

function alias_entry_json() {
    local minor="${1}"
    local ref="${2}"
    cat <<-END
{
  "name": "v${minor}-latest",
  "ref": "v${ref}"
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
    if [[ "${DRY_RUN}" == "true" ]]; then
        return
    fi
    local template
    template=$(version_entry_json "${1}")

    # Insert the new key above the old one (https://stackoverflow.com/questions/74368503/is-it-possible-to-insert-an-element-into-a-middle-of-array-in-yaml-using-yq)
    # shellcheck disable=SC2016
    yq -i '.versions |= (
        (.[] | select(.name == "v'"${2}"'") | key) as $pos |
        .[:$pos] +
        ['"${template}"'] +
        .[$pos:])' "${VERSIONS_YAML_PATH}"
}

# Insert a brand-new minor series (alias + concrete version) at the top of versions.yaml.
# This matches the historical manual flow for the first beta/rc/stable of a new minor.
function add_minor_series_at_top() {
    local version="${1}"
    local minor
    minor=$(minor_of "${version}")

    echo "Adding new minor series ${minor} at version ${version}"
    if [[ "${DRY_RUN}" == "true" ]]; then
        return
    fi

    local alias_json entry_json
    alias_json=$(alias_entry_json "${minor}" "${version}")
    entry_json=$(version_entry_json "${version}")

    yq -i '.versions = ['"${alias_json}"', '"${entry_json}"'] + .versions' "${VERSIONS_YAML_PATH}"
}

# Replace an existing pre-release concrete entry (and its -latest alias) with a newer tag.
function replace_prerelease_version() {
    local old_version="${1}"
    local new_version="${2}"
    local minor
    minor=$(minor_of "${new_version}")

    echo "Updating pre-release ${old_version} -> ${new_version}"
    if [[ "${DRY_RUN}" == "true" ]]; then
        return
    fi

    local entry_json
    entry_json=$(version_entry_json "${new_version}")

    # shellcheck disable=SC2016
    yq -i '
      (.versions[] | select(.name == "v'"${old_version}"'")) = '"${entry_json}"' |
      (.versions[] | select(.name == "v'"${minor}"'-latest").ref) = "v'"${new_version}"'"
    ' "${VERSIONS_YAML_PATH}"
}

function update_alias() {
    local name="${1}"
    local ref="${2}"
    echo "Updating alias ${name} to point to ${ref}"
    if [[ "${DRY_RUN}" == "true" ]]; then
        return
    fi
    yq eval "( .versions[] | select(.name == \"${name}\").ref ) = \"${ref}\"" -i "${VERSIONS_YAML_PATH}"
}

function update_mirror_istio_minors() {
    local new_minor="${1}"
    if [[ ! -f "${MAKEFILE_PATH}" ]]; then
        return
    fi

    local current
    current=$(grep -E '^MIRROR_ISTIO_MINORS \?=' "${MAKEFILE_PATH}" | sed -E 's/^MIRROR_ISTIO_MINORS \?= //')
    if [[ -z "${current}" ]]; then
        return
    fi

    # Keep existing minors, append the new one if missing, and put newest first.
    local combined
    combined=$(echo -e "${new_minor}\n${current// /$'\n'}" | awk 'NF' | awk '!seen[$0]++' | tr '\n' ' ' | sed 's/[[:space:]]*$//')

    if [[ "${combined}" == "${current}" ]]; then
        return
    fi

    echo "Updating MIRROR_ISTIO_MINORS: '${current}' -> '${combined}'"
    if [[ "${DRY_RUN}" == "true" ]]; then
        return
    fi
    sed -i -E "s|^MIRROR_ISTIO_MINORS \\?= .*|MIRROR_ISTIO_MINORS ?= ${combined}|" "${MAKEFILE_PATH}"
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

    echo "Changelog: Add support for Istio ${formatted}"
    if [[ "${DRY_RUN}" == "true" ]]; then
        return
    fi

    local fragment="${changelog_dir}/add-istio-${versions[0]}.yaml"
    cat > "$fragment" <<EOF
category: added
title: Add support for Istio ${formatted}
EOF
}

function get_all_releases() {
    if [[ -n "${ISTIO_RELEASES_FILE}" ]]; then
        # Allow comments and blank lines in fixture files.
        grep -Ev '^\s*(#|$)' "${ISTIO_RELEASES_FILE}"
        return
    fi

    local page=1 response release_count
    while true; do
        if ! response=$(curl --fail-with-body -sSL "https://api.github.com/repos/istio/istio/releases?per_page=100&page=${page}"); then
            printf 'GitHub releases API failed; falling back to git ls-remote tags.\n' >&2
            git ls-remote --tags https://github.com/istio/istio.git \
                | awk '{print $2}' \
                | sed -E 's#^refs/tags/##' \
                | grep -Ev '\^\{\}$'
            return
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

function highest_supported_minor() {
    yq -r '.versions[]
        | select(.eol != true)
        | select(.name | test("-latest$"))
        | .name' "${VERSIONS_YAML_PATH}" \
        | sed -E 's/^v//; s/-latest$//' \
        | sort -V \
        | tail -n 1
}

function existing_prerelease_for_minor() {
    local minor="${1}"
    yq -r '.versions[]
        | select(.eol != true)
        | select(.ref == null)
        | select(.version != null)
        | .version' "${VERSIONS_YAML_PATH}" \
        | grep -E "^${minor//./\\.}\\.[0-9]+-(alpha|beta|rc)\\.[0-9]+$" \
        | sort -V \
        | tail -n 1 || true
}

function has_non_eol_latest_alias() {
    local minor="${1}"
    yq -e ".versions[] | select(.name == \"v${minor}-latest\") | select(.eol != true)" \
        "${VERSIONS_YAML_PATH}" >/dev/null 2>&1
}

function latest_tag_for_minor() {
    local minor="${1}"
    local all_tags="${2}"
    local stable prerelease

    stable=$(echo "${all_tags}" | grep -E "^${minor//./\\.}\\.[0-9]+$" | sort -V | tail -n 1 || true)
    if [[ -n "${stable}" ]]; then
        echo "${stable}"
        return
    fi

    prerelease=$(echo "${all_tags}" | grep -E "^${minor//./\\.}\\.[0-9]+-(alpha|beta|rc)\\.[0-9]+$" | sort -V | tail -n 1 || true)
    echo "${prerelease}"
}

# Discover minors newer than the highest non-EOL series in versions.yaml and
# scaffold either their latest stable or (if none yet) latest official pre-release.
# Also advances an already scaffolded pre-release entry when a newer tag appears.
function update_new_minors() {
    local all_releases
    all_releases=$(get_all_releases)

    local highest
    highest=$(highest_supported_minor)
    if [[ -z "${highest}" ]]; then
        echo "No non-EOL -latest aliases found in ${VERSIONS_YAML_PATH}; skipping new minor detection."
        return
    fi
    echo "Highest supported minor in versions.yaml: ${highest}"

    local candidate_minors
    candidate_minors=$(echo "${all_releases}" \
        | grep -E '^[0-9]+\.[0-9]+\.[0-9]+(-(alpha|beta|rc)\.[0-9]+)?$' \
        | while read -r tag; do minor_of "${tag}"; done \
        | sort -V \
        | uniq)

    local new_versions=()
    local minor tag existing_prerelease
    for minor in ${candidate_minors}; do
        # Only look forward from the current highest supported minor.
        if [[ "$(printf '%s\n%s\n' "${highest}" "${minor}" | sort -V | tail -n 1)" != "${minor}" ]]; then
            continue
        fi
        if [[ "${minor}" == "${highest}" ]]; then
            # Same minor: only relevant if we previously added a pre-release and need to bump or replace it.
            existing_prerelease=$(existing_prerelease_for_minor "${minor}")
            if [[ -z "${existing_prerelease}" ]]; then
                continue
            fi
            tag=$(latest_tag_for_minor "${minor}" "${all_releases}")
            if [[ -z "${tag}" || "${tag}" == "${existing_prerelease}" ]]; then
                continue
            fi
            if ! charts_available "${tag}"; then
                continue
            fi
            replace_prerelease_version "${existing_prerelease}" "${tag}"
            new_versions+=("${tag}")
            continue
        fi

        # Newer minor than anything currently supported.
        if has_non_eol_latest_alias "${minor}"; then
            continue
        fi

        tag=$(latest_tag_for_minor "${minor}" "${all_releases}")
        if [[ -z "${tag}" ]]; then
            continue
        fi
        if ! charts_available "${tag}"; then
            continue
        fi

        existing_prerelease=$(existing_prerelease_for_minor "${minor}")
        if [[ -n "${existing_prerelease}" ]]; then
            if [[ "${existing_prerelease}" != "${tag}" ]]; then
                replace_prerelease_version "${existing_prerelease}" "${tag}"
                new_versions+=("${tag}")
            fi
            continue
        fi

        add_minor_series_at_top "${tag}"
        update_mirror_istio_minors "${minor}"
        new_versions+=("${tag}")
        # Subsequent candidates should compare against the minor we just added.
        highest="${minor}"
    done

    add_changelog_entry "${new_versions[@]}"
}

function update_stable() {
    local all_releases
    all_releases=$(get_all_releases | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' || true)
    local supported_versions
    supported_versions=$(yq '.versions[] | select(.name != "*.*-*.*") | .name' "${VERSIONS_YAML_PATH}" | list_only_latest)
    local new_versions=()
    # For each supported version, look for a greater version in the all_releases list
    local version latest_release
    for version in ${supported_versions}; do
        version="${version:1}" # remove 'v' prefix, e.g. v1.21.0 => 1.21.0
        # Skip pre-release concrete entries; those are handled by update_new_minors.
        if is_prerelease_tag "${version}"; then
            continue
        fi
        IFS="." read -r -a version_array <<< "${version}" # split version into an array for major, minor and patch
        latest_release=$(echo "${all_releases}" | grep -E "^${version_array[0]}\\.${version_array[1]}\\.[0-9]+$" | sort -V | tail -n 1 || true)
        if [[ -n "${latest_release}" && "${version}" != "${latest_release}" ]]; then
            if ! charts_available "${latest_release}"; then
                continue
            fi
            add_stable_version "${latest_release}" "${version}"
            update_alias "v${version_array[0]}.${version_array[1]}-latest" "v${latest_release}"
            new_versions+=("${latest_release}")
        fi
    done
    add_changelog_entry "${new_versions[@]}"
}

function update_prerelease() {
    # get only dev versions containing commit hash and ignore official alpha/beta builds
    # (official minor pre-releases are handled by update_new_minors).
    VERSION_CURRENT=$(yq '.versions[] | select(.name | test("^v?[0-9]+\\.[0-9]+\\.[0-9]+.*\\.[0-9a-f]{8}$")) | .name' "${VERSIONS_YAML_PATH}")
    if [[ -z "${VERSION_CURRENT}" ]]; then
        echo "No master/dev pre-release entry found; skipping update_prerelease."
        return
    fi
    COMMIT=$(yq '.versions[] | select(.name == '\""${VERSION_CURRENT}"\"') | "git ls-remote --heads " + .repo + ".git " + .branch + " | cut -f 1"' "${VERSIONS_YAML_PATH}" | sh)
    CURRENT=$(yq '.versions[] | select(.name == '\""${VERSION_CURRENT}"\"') | .commit' "${VERSIONS_YAML_PATH}")

    if [ "${COMMIT}" == "${CURRENT}" ]; then
        echo "${VERSIONS_YAML_PATH} is already up-to-date with latest commit ${COMMIT}."
        return
    fi

    echo Updating "${VERSION_CURRENT}" to commit "${COMMIT}"
    if [[ "${DRY_RUN}" == "true" ]]; then
        echo "Dry-run: would wait for https://blob.istio.io/istio-build/dev/${COMMIT} and update master entry."
        return
    fi

    echo "Verifying the artifacts are available, this might take a while - you can abort the wait with CTRL+C"

    URL="https://blob.istio.io/istio-build/dev/${COMMIT}"
    until curl --output /dev/null --silent --head --fail --location "${URL}"; do
        echo -n '.'
        sleep "${SLEEP_TIME}"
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

update_new_minors
update_stable
update_prerelease
