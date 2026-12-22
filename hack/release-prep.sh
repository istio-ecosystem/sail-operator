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

# Prepare a Sail Operator release on a release-X.Y branch. Run it on a checkout
# of the release branch after the new Istio patch version(s) landed in
# pkg/istioversion/versions.yaml. It creates up to three commits on the current
# HEAD (each is skipped when there is nothing to change):
#   1) Bump VERSION and PREVIOUS_VERSION in Makefile.core.mk
#   2) Pin istio.io/* Go deps to the latest Istio release tag of the branch and run make gen
#   3) Collect changelog fragments into CHANGELOG.md via hack/update-changelog.sh
#
# Used by .github/workflows/release-prep.yaml, which pushes the result and opens the PR.
#
# Usage:
#   hack/release-prep.sh [--version X.Y.Z] [--release-branch release-X.Y] [--repo OWNER/NAME] [--skip-catalog-check]
#
# Environment:
#   GH_TOKEN / GITHUB_TOKEN  — used by gh (release checklist lookup, catalog check)
#   GITHUB_OUTPUT            — if set, target/previous/istio_version are written to it

set -euo pipefail

usage() {
  cat <<'EOF'
Usage: hack/release-prep.sh [options]

Options:
  --version X.Y.Z          Target operator VERSION. Default: next patch of VERSION in
                           Makefile.core.mk, or VERSION itself while the
                           "Release Sail Operator <VERSION>" checklist issue is open
  --release-branch NAME    Release branch (default: current git branch)
  --repo OWNER/NAME        GitHub repo of the release checklist issues
                           (default: $GITHUB_REPOSITORY or istio-ecosystem/sail-operator)
  --skip-catalog-check     Do not cross-check VERSION against community-operators-prod
                           (e.g. when testing in a fork whose VERSION is behind)
  -h, --help               Show this help
EOF
}

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${REPO_ROOT}"

REPO="${GITHUB_REPOSITORY:-istio-ecosystem/sail-operator}"
VERSION_OVERRIDE=""
RELEASE_BRANCH=""
SKIP_CATALOG_CHECK=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --version)
      VERSION_OVERRIDE="${2:-}"
      shift 2
      ;;
    --release-branch)
      RELEASE_BRANCH="${2:-}"
      shift 2
      ;;
    --repo)
      REPO="${2:-}"
      shift 2
      ;;
    --skip-catalog-check)
      SKIP_CATALOG_CHECK=true
      shift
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

# Prefer GH_TOKEN; fall back to GITHUB_TOKEN (Actions default).
if [[ -z "${GH_TOKEN:-}" && -n "${GITHUB_TOKEN:-}" ]]; then
  export GH_TOKEN="${GITHUB_TOKEN}"
fi

RELEASE_BRANCH="${RELEASE_BRANCH:-$(git rev-parse --abbrev-ref HEAD)}"
if [[ ! "${RELEASE_BRANCH}" =~ ^release-[0-9]+\.[0-9]+$ ]]; then
  echo "Release branch must be release-X.Y, got '${RELEASE_BRANCH}' (pass --release-branch)" >&2
  exit 1
fi
MINOR="${RELEASE_BRANCH#release-}"

if [[ -n "$(git status --porcelain --untracked-files=no)" ]]; then
  echo "Working tree has uncommitted changes; commit or stash them first" >&2
  exit 1
fi

makefile_var() {
  grep -E "^$1 \?=" Makefile.core.mk | head -1 | sed -E "s/^$1 \?=[[:space:]]*//"
}

next_patch() {
  echo "$1" | awk -F. '{print $1"."$2"."$3+1}'
}

# --- Compute versions ---

# VERSION in Makefile.core.mk is the source of truth: on a release branch it holds
# the last released version, as it is only bumped by this script.
CURRENT=$(makefile_var VERSION)
CURRENT_PREVIOUS=$(makefile_var PREVIOUS_VERSION)
echo "Current VERSION: ${CURRENT}, PREVIOUS_VERSION: ${CURRENT_PREVIOUS}"

if [[ -n "${VERSION_OVERRIDE}" ]]; then
  TARGET="${VERSION_OVERRIDE}"
else
  # Exception: a re-run after the prep PR was merged. VERSION is already bumped and
  # the "Release Sail Operator <VERSION>" checklist is still open, so keep VERSION
  # and only refresh the pins and changelog (e.g. Istio versions added meanwhile).
  IN_PROGRESS=$(gh issue list --repo "${REPO}" --state open \
    --search "in:title \"Release Sail Operator ${CURRENT}\"" --json number,title \
    --jq ".[] | select(.title == \"Release Sail Operator ${CURRENT}\") | .number" | head -1)
  if [[ -n "${IN_PROGRESS}" ]]; then
    echo "Release ${CURRENT} is in progress (checklist #${IN_PROGRESS} is open in ${REPO}); keeping VERSION ${CURRENT}"
    TARGET="${CURRENT}"
  else
    TARGET=$(next_patch "${CURRENT}")
  fi
fi

if [[ "${TARGET}" == "${CURRENT}" ]]; then
  PREVIOUS="${CURRENT_PREVIOUS}"
else
  # The version being replaced is the one OLM upgrades from.
  PREVIOUS="${CURRENT}"
fi

# community-operators-prod is the source of truth for what was actually
# published. When preparing the next release, the version being replaced
# (CURRENT, which becomes PREVIOUS) must be the latest published version
# of this minor; halt otherwise:
#  - catalog behind: the CURRENT bundle PR is not merged yet, so that
#    release is not finished (see its checklist);
#  - catalog ahead: VERSION was not bumped after the last release.
# Skipped while a release is in progress (TARGET == CURRENT): the catalog
# legitimately lags behind the repo until the bundle is published.
if [[ "${TARGET}" != "${CURRENT}" && "${SKIP_CATALOG_CHECK}" != true ]]; then
  if ! PUBLISHED_VERSIONS=$(gh api repos/redhat-openshift-ecosystem/community-operators-prod/contents/operators/sailoperator --jq '.[].name'); then
    echo "Failed to list sailoperator versions in community-operators-prod" >&2
    exit 1
  fi
  # Exact X.Y.Z entries of this minor; excludes nightlies and rcs.
  PUBLISHED=$(grep -E "^${MINOR//./\\.}\.[0-9]+$" <<< "${PUBLISHED_VERSIONS}" | sort -V | tail -1 || true)
  echo "Latest ${MINOR}.x published in community-operators-prod: ${PUBLISHED:-none}"
  if [[ "${PUBLISHED}" != "${CURRENT}" ]]; then
    echo "VERSION ${CURRENT} on ${RELEASE_BRANCH} is not the latest published ${MINOR}.x version in community-operators-prod (latest: ${PUBLISHED:-none})." >&2
    echo "Either the ${CURRENT} bundle is not published yet (finish that release first), or VERSION was not bumped after ${PUBLISHED} was released." >&2
    exit 1
  fi
fi

# Latest stable Istio patch of the branch's own minor (versions.yaml lists newest first).
ISTIO_VERSION=$(grep -E "^[[:space:]]+version: ${MINOR//./\\.}\.[0-9]+$" pkg/istioversion/versions.yaml \
  | head -1 | sed -E 's/.*version:[[:space:]]*//')
if [[ -z "${ISTIO_VERSION}" ]]; then
  echo "Could not find a stable Istio ${MINOR}.x version in pkg/istioversion/versions.yaml" >&2
  exit 1
fi

echo "TARGET=${TARGET} PREVIOUS=${PREVIOUS} ISTIO=${ISTIO_VERSION}"
if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
  {
    echo "target=${TARGET}"
    echo "previous=${PREVIOUS}"
    echo "istio_version=${ISTIO_VERSION}"
  } >> "${GITHUB_OUTPUT}"
fi

# --- Commit 1: bump VERSION and PREVIOUS_VERSION ---

sed -i -E "s/^VERSION \?=.*/VERSION ?= ${TARGET}/" Makefile.core.mk
sed -i -E "s/^PREVIOUS_VERSION \?=.*/PREVIOUS_VERSION ?= ${PREVIOUS}/" Makefile.core.mk
grep -E '^(VERSION|PREVIOUS_VERSION) \?=' Makefile.core.mk
if git diff --quiet; then
  echo "VERSION/PREVIOUS_VERSION already set; skipping commit"
else
  git commit -s -am "Bump VERSION to ${TARGET}" -m "Set PREVIOUS_VERSION to ${PREVIOUS}."
fi

# --- Commit 2: pin Istio Go dependencies and run make gen ---

# istio/istio tags have no "v" prefix, so Go resolves them to a pseudo-version
# of the tagged commit; istio.io/api and istio.io/client-go have regular semver tags.
go get "istio.io/istio@${ISTIO_VERSION}" "istio.io/client-go@v${ISTIO_VERSION}" "istio.io/api@v${ISTIO_VERSION}"
go mod tidy
grep -E 'istio\.io/(istio|client-go|api) ' go.mod

# Istio tags are annotated; ^{} dereferences them to the tagged commit.
ISTIO_SHA=$(git ls-remote https://github.com/istio/istio.git "refs/tags/${ISTIO_VERSION}^{}" | cut -c1-12)
if [[ -z "${ISTIO_SHA}" ]] || ! grep -qE "istio\.io/istio v0\.0\.0-[0-9]+-${ISTIO_SHA}$" go.mod; then
  echo "istio.io/istio in go.mod does not point to the ${ISTIO_VERSION} tag commit ${ISTIO_SHA:-<not found>}" >&2
  exit 1
fi

untracked_files() {
  git ls-files --others --exclude-standard | sort
}
# Stage tracked changes and files newly created by make gen, but not unrelated
# untracked files that already existed in a local checkout.
UNTRACKED_BEFORE=$(untracked_files)
make gen
git add -u
comm -13 <(echo "${UNTRACKED_BEFORE}") <(untracked_files) | while IFS= read -r f; do
  if [[ -n "${f}" ]]; then
    git add -- "${f}"
  fi
done
if git diff --cached --quiet; then
  echo "Go dependencies already pinned and generated files up to date; skipping commit"
else
  git commit -s -m "Pin Istio Go dependencies to ${ISTIO_VERSION}" -m "Pin istio.io/istio, istio.io/client-go and istio.io/api to the ${ISTIO_VERSION} release and regenerate with make gen."
fi

# --- Commit 3: generate changelog ---

./hack/update-changelog.sh "${TARGET}"
git add -A CHANGELOG.md changelog/
if git diff --cached --quiet; then
  echo "No changelog fragments; skipping commit"
else
  git commit -s -m "Generate changelog for ${TARGET}"
fi
