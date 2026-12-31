#!/usr/bin/env bash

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

# Generate a test File-Based Catalog (FBC) for a locally generated bundle.
#
# The catalog mirrors what hack/operatorhub/publish-bundle.sh ships to
# community-operators-prod: the same channels, replaces edge and skipRange
# that publish-bundle.sh writes to release-config.yaml. It is used by
# .github/workflows/olm-e2e-sail.yaml to install the operator via OLM
# (CatalogSource + Subscription) the way a real user does, before the bundle
# is published.
#
# The channel entry for the previous version is backed by the community
# pipeline bundle image, so the replaces edge points at a real, installable
# bundle. opm validate only checks that the catalog is well-formed (e.g. a
# single channel head); it accepts a replaces edge to an entry that is not in
# the channel, so the edge itself is verified against the published
# community catalog below.
#
# Usage:
#   hack/operatorhub/generate-fbc.sh --bundle-image IMG [options]

set -euo pipefail

usage() {
  cat <<'EOF'
Usage: hack/operatorhub/generate-fbc.sh [options]

Generates <output-dir>/catalog.yaml (FBC) and <output-dir>/catalog.Dockerfile
(catalog image build), and validates the catalog with opm.

Options:
  --bundle-image IMG           Bundle image of the generated operator version (required)
  --csv-file PATH              CSV of the generated bundle; the channel entry name is
                               read from its metadata.name
                               (default: bundle/manifests/sailoperator.clusterserviceversion.yaml)
  --version X.Y.Z              Version of the generated bundle (default: spec.version of
                               --csv-file); used for the olm.package version, the default
                               skipRange, the replaces verification and as a fallback
                               entry name (<package>.v<version>)
  --channels LIST              Comma-separated channels to publish the version in
                               (default: stable)
  --default-channel NAME       defaultChannel of the package (default: first of --channels)
  --replaces X.Y.Z             Previous released operator version; adds a replaces edge
                               and a channel entry for it backed by the community bundle
                               image. Omit for a single-entry catalog with no upgrade edge.
  --previous-bundle-image IMG  Bundle image backing the previous version entry
                               (default: quay.io/community-operator-pipeline-prod/sailoperator:<replaces>)
  --skip-range RANGE           skipRange of the new entries
                               (default: '>=1.0.0 <version>', same as publish-bundle.sh)
  --package NAME               Package name (default: sailoperator)
  --community-fbc URL          Published FBC template the replaces edge is verified
                               against (default: community-operators-prod basic.yaml;
                               pass an empty value to skip the verification)
  --require-unpublished        Fail if the bundle version is already present in any
                               target channel of the published catalog (pre-release
                               check; the default is to tolerate it for re-runs)
  --output-dir DIR             Output directory (default: catalog-fbc)
  --opm PATH                   opm binary used for validation (default: opm; install
                               with 'make opm')
  --opm-base-image IMG         Base image for the generated Dockerfile
                               (default: quay.io/operator-framework/opm:latest)
  -h, --help                   Show this help
EOF
}

PACKAGE="sailoperator"
BUNDLE_IMAGE=""
CSV_FILE="bundle/manifests/sailoperator.clusterserviceversion.yaml"
VERSION=""
CHANNELS="stable"
DEFAULT_CHANNEL=""
REPLACES=""
PREVIOUS_BUNDLE_IMAGE=""
SKIP_RANGE=""
COMMUNITY_FBC="https://raw.githubusercontent.com/redhat-openshift-ecosystem/community-operators-prod/main/operators/sailoperator/catalog-templates/basic.yaml"
REQUIRE_UNPUBLISHED="false"
OUTPUT_DIR="catalog-fbc"
OPM="opm"
OPM_BASE_IMAGE="quay.io/operator-framework/opm:latest"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --bundle-image)
      BUNDLE_IMAGE="${2:-}"
      shift 2
      ;;
    --csv-file)
      CSV_FILE="${2:-}"
      shift 2
      ;;
    --version)
      VERSION="${2:-}"
      shift 2
      ;;
    --channels)
      CHANNELS="${2:-}"
      shift 2
      ;;
    --default-channel)
      DEFAULT_CHANNEL="${2:-}"
      shift 2
      ;;
    --replaces)
      REPLACES="${2:-}"
      shift 2
      ;;
    --previous-bundle-image)
      PREVIOUS_BUNDLE_IMAGE="${2:-}"
      shift 2
      ;;
    --skip-range)
      SKIP_RANGE="${2:-}"
      shift 2
      ;;
    --package)
      PACKAGE="${2:-}"
      shift 2
      ;;
    --community-fbc)
      COMMUNITY_FBC="${2:-}"
      shift 2
      ;;
    --require-unpublished)
      REQUIRE_UNPUBLISHED="true"
      shift
      ;;
    --output-dir)
      OUTPUT_DIR="${2:-}"
      shift 2
      ;;
    --opm)
      OPM="${2:-}"
      shift 2
      ;;
    --opm-base-image)
      OPM_BASE_IMAGE="${2:-}"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [[ -z "${BUNDLE_IMAGE}" ]]; then
  echo "--bundle-image is required" >&2
  usage >&2
  exit 1
fi

# The channel entry name must match metadata.name of the CSV inside the bundle
# image; OLM resolves the entry against it. Prefer the generated CSV file and
# fall back to the <package>.v<version> naming convention. The bundle version
# defaults to the CSV spec.version.
ENTRY_NAME=""
if [[ -n "${CSV_FILE}" && -f "${CSV_FILE}" ]]; then
  ENTRY_NAME=$(yq '.metadata.name' "${CSV_FILE}")
  if [[ -z "${VERSION}" ]]; then
    VERSION=$(yq '.spec.version' "${CSV_FILE}")
    [[ "${VERSION}" == "null" ]] && VERSION=""
  fi
fi
if [[ -z "${VERSION}" ]]; then
  echo "Could not determine the bundle version (CSV file: ${CSV_FILE:-<unset>}); pass --version" >&2
  exit 1
fi
if [[ -z "${ENTRY_NAME}" || "${ENTRY_NAME}" == "null" ]]; then
  ENTRY_NAME="${PACKAGE}.v${VERSION}"
fi
echo "Channel entry name: ${ENTRY_NAME}"

REPLACES_ENTRY=""
if [[ -n "${REPLACES}" ]]; then
  if [[ "${REPLACES}" == "${VERSION}" ]]; then
    echo "--replaces must not equal the bundle version (${VERSION})" >&2
    exit 1
  fi
  REPLACES_ENTRY="${PACKAGE}.v${REPLACES}"
  if [[ -z "${PREVIOUS_BUNDLE_IMAGE}" ]]; then
    PREVIOUS_BUNDLE_IMAGE="quay.io/community-operator-pipeline-prod/sailoperator:${REPLACES}"
  fi
fi

# Mirror the publish-bundle.sh default written to release-config.yaml.
if [[ -z "${SKIP_RANGE}" ]]; then
  SKIP_RANGE=">=1.0.0 <${VERSION}"
fi

IFS=',' read -r -a CHANNEL_LIST <<< "${CHANNELS}"
if [[ -z "${DEFAULT_CHANNEL}" ]]; then
  DEFAULT_CHANNEL="${CHANNEL_LIST[0]}"
fi

# Verify the replaces edge against the published catalog, the same way
# publish-bundle.sh auto-detects PREVIOUS_VERSION: the replaced entry must be
# the newest published entry of the bundle's minor series in every target
# channel that already exists there (or the channel head when the minor is
# new). A wrong PREVIOUS_VERSION produces a broken upgrade graph — either
# pointing at a version that is not in the catalog, or skipping over a
# published one. A channel that does not exist yet (new minor) is only
# warned about.
if [[ ( -n "${REPLACES_ENTRY}" || "${REQUIRE_UNPUBLISHED}" == "true" ) && -n "${COMMUNITY_FBC}" ]]; then
  MINOR_SERIES=$(cut -d. -f1,2 <<< "${VERSION}")
  COMMUNITY_FILE=$(mktemp)
  trap 'rm -f "${COMMUNITY_FILE}"' EXIT
  if ! curl -sfL "${COMMUNITY_FBC}" -o "${COMMUNITY_FILE}"; then
    echo "Could not fetch the community FBC: ${COMMUNITY_FBC}" >&2
    exit 1
  fi
  if [[ "${REQUIRE_UNPUBLISHED}" == "true" ]]; then
    for channel in "${CHANNEL_LIST[@]}"; do
      ENTRIES=$(yq ".entries[] | select(.schema == \"olm.channel\" and .name == \"${channel}\").entries[].name" "${COMMUNITY_FILE}")
      if grep -qx "${ENTRY_NAME}" <<< "${ENTRIES}"; then
        echo "ERROR: ${ENTRY_NAME} is already present in channel ${channel} of the published catalog (${COMMUNITY_FBC})" >&2
        echo "This looks like an after-release re-run. Re-run with release_phase=after-release, or bump VERSION." >&2
        exit 1
      fi
    done
    echo "Pre-release check OK: ${ENTRY_NAME} is not yet in the published catalog"
  fi
  if [[ -n "${REPLACES_ENTRY}" ]]; then
  MINOR_PATTERN="^${PACKAGE}\\.v${MINOR_SERIES//./\\.}\\."
  for channel in "${CHANNEL_LIST[@]}"; do
    ENTRIES=$(yq ".entries[] | select(.schema == \"olm.channel\" and .name == \"${channel}\").entries[].name" "${COMMUNITY_FILE}")
    if [[ -z "${ENTRIES}" ]]; then
      echo "WARNING: channel ${channel} does not exist in the community catalog yet; skipping its replaces verification"
      continue
    fi
    # The version being released may already be published (re-run); exclude it
    # so the expected replaces target is the entry below it.
    OTHER_ENTRIES=$(grep -vx "${ENTRY_NAME}" <<< "${ENTRIES}" || true)
    if [[ -z "${OTHER_ENTRIES}" ]]; then
      # Only the version being released is in the channel: it was published
      # already (re-run of the workflow for a shipped release); there is
      # nothing below it to verify the edge against.
      echo "WARNING: channel ${channel} contains only ${ENTRY_NAME}; the release appears to be published already, skipping its replaces verification"
      continue
    fi
    # Patch releases replace the newest published entry of their own minor
    # series; a new minor (.0) replaces the channel head. grep finds nothing
    # for a new minor, which must not fail the script (set -e + pipefail).
    EXPECTED=$(grep -E "${MINOR_PATTERN}" <<< "${OTHER_ENTRIES}" | sort -V | tail -1 || true)
    if [[ -z "${EXPECTED}" ]]; then
      EXPECTED=$(sort -V <<< "${OTHER_ENTRIES}" | tail -1)
    fi
    if [[ "${REPLACES_ENTRY}" != "${EXPECTED}" ]]; then
      echo "ERROR: ${REPLACES_ENTRY} (from --replaces ${REPLACES}) does not match the newest published entry of channel ${channel} in ${COMMUNITY_FBC}" >&2
      if grep -qx "${REPLACES_ENTRY}" <<< "${OTHER_ENTRIES}"; then
        echo "It is an older entry: a version published after it would be skipped by the upgrade graph." >&2
      else
        echo "It is not an entry of the channel at all: the upgrade graph would be broken." >&2
      fi
      echo "Expected replaces: ${EXPECTED}" >&2
      echo "Check PREVIOUS_VERSION in Makefile.core.mk against the published catalog." >&2
      echo "Channel entries:" >&2
      echo "${ENTRIES}" >&2
      exit 1
    fi
  done
  echo "Replaces edge ${ENTRY_NAME} -> ${REPLACES_ENTRY} verified against the community catalog"
  fi
fi

mkdir -p "${OUTPUT_DIR}"
rm -f "${OUTPUT_DIR}/catalog.yaml"

# A YAML document stream needs an explicit --- separator before every document;
# yq does not emit them when a list is split into documents, so print one here.
write_doc() {
  echo "---"
  cat
}

{
  # Package blob.
  write_doc <<EOF
schema: olm.package
name: ${PACKAGE}
defaultChannel: ${DEFAULT_CHANNEL}
EOF

  # Channel blobs. The replaced entry is emitted without replaces/skipRange:
  # its own edges belong to the release that shipped it.
  for channel in "${CHANNEL_LIST[@]}"; do
    write_doc <<EOF
schema: olm.channel
package: ${PACKAGE}
name: ${channel}
entries:
EOF
    if [[ -n "${REPLACES_ENTRY}" ]]; then
      echo "  - name: ${REPLACES_ENTRY}"
    fi
    echo "  - name: ${ENTRY_NAME}"
    if [[ -n "${REPLACES_ENTRY}" ]]; then
      echo "    replaces: ${REPLACES_ENTRY}"
    fi
    if [[ -n "${SKIP_RANGE}" ]]; then
      echo "    skipRange: '${SKIP_RANGE}'"
    fi
  done

  # Bundle blobs. name must match the CSV metadata.name inside the image; the
  # olm.package property is required by opm validate.
  if [[ -n "${REPLACES_ENTRY}" ]]; then
    write_doc <<EOF
schema: olm.bundle
package: ${PACKAGE}
name: ${REPLACES_ENTRY}
image: ${PREVIOUS_BUNDLE_IMAGE}
properties:
- type: olm.package
  value:
    packageName: ${PACKAGE}
    version: ${REPLACES}
EOF
  fi
  write_doc <<EOF
schema: olm.bundle
package: ${PACKAGE}
name: ${ENTRY_NAME}
image: ${BUNDLE_IMAGE}
properties:
- type: olm.package
  value:
    packageName: ${PACKAGE}
    version: ${VERSION}
EOF
} > "${OUTPUT_DIR}/catalog.yaml"

# Validate before adding the Dockerfile: opm validate parses every file in the
# directory and rejects non-YAML content.
echo "Validating ${OUTPUT_DIR}/catalog.yaml with ${OPM} ..."
"${OPM}" validate "${OUTPUT_DIR}"

# Catalog image Dockerfile: the opm base image serves /configs and the label
# tells OLM where the config is. --cache-enforce-integrity=false is required:
# opm serve (>= v1.73.0) enables the cache integrity check by default whenever
# --cache-dir is set, and a fresh or partially populated cache dir (OLM mounts
# a new emptyDir per catalog pod) fails that check with a fatal error, so the
# catalog pod crash-loops forever. With the check off, a missing cache digest
# means the cache is rebuilt from the image content.
cat > "${OUTPUT_DIR}/catalog.Dockerfile" <<EOF
FROM ${OPM_BASE_IMAGE}
ENTRYPOINT ["/bin/opm"]
CMD ["serve", "/configs", "--cache-dir=/tmp/cache", "--cache-enforce-integrity=false"]
LABEL operators.operatorframework.io.index.configs.v1=/configs
ADD catalog.yaml /configs/index.yaml
EOF

echo "Generated ${OUTPUT_DIR}/catalog.yaml and ${OUTPUT_DIR}/catalog.Dockerfile"
