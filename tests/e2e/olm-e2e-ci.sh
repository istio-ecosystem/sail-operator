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

# CI-only entry point for OLM E2E (.github/workflows/olm-e2e-sail.yaml).
# Not intended for local use.
#
# Installs the operator from a generated catalog image via OLM (CatalogSource
# + Subscription) — the way a user installing from OperatorHub does — then
# runs the e2e suite against the OLM-deployed operator. Unlike the helm-based
# crc-e2e-ci.sh, this exercises the OLM bundle and the catalog upgrade graph
# before they are published.
#
# When UPGRADE_FROM_VERSION is set, the operator is first installed at that
# (previous) version, then upgraded to OPERATOR_VERSION through the catalog's
# replaces edge, before the tests run. The Subscription stays on manual
# approval for the whole run: OLM fixes an InstallPlan's approval mode at
# creation time and never re-approves an already pending plan, so switching
# the Subscription to automatic after the initial install would leave the
# upgrade InstallPlan stuck in RequiresApproval. Both plans are therefore
# approved explicitly (the same way OLM's own e2e tests drive manual
# upgrades). This validates the OLM upgrade machinery end to end; the
# correctness of PREVIOUS_VERSION itself is verified by
# hack/operatorhub/generate-fbc.sh against the published community catalog
# (a catalog generated from a wrong PREVIOUS_VERSION is self-consistent, so
# only that check can catch it).

set -euo pipefail

tier="${1:-smoke}"
workspace="${WORKSPACE:?WORKSPACE is required}"
build_image="${BUILD_IMAGE:?BUILD_IMAGE is required}"
catalog_img="${CATALOG_IMG:?CATALOG_IMG is required}"
operator_tag="${OPERATOR_TAG:?OPERATOR_TAG is required}"
operator_version="${OPERATOR_VERSION:?OPERATOR_VERSION is required}"
upgrade_from_version="${UPGRADE_FROM_VERSION:-}"
artifacts_root="${ARTIFACTS_ROOT:-${workspace}/artifacts}"
namespace="${NAMESPACE:-sail-operator}"
package="${PACKAGE:-sailoperator}"
channel="${CHANNEL:-stable}"
catalog_source="sail-operator-catalog"

mkdir -p "${artifacts_root}"

# Prefer oc (the OLM resources below use operators.coreos.com APIs available
# on any cluster with OLM; the workflow runs against CRC OpenShift).
command="kubectl"
if command -v oc &>/dev/null; then
  command="oc"
fi

# metadata.name of the installed CSV with the given spec.version. OLM keeps
# the replaced CSV around during upgrades, so selecting by version is
# unambiguous.
csv_name_by_version() {
  local version="$1"
  "${command}" get csv -n "${namespace}" \
    -o 'jsonpath={range .items[*]}{.metadata.name}{" "}{.spec.version}{"\n"}{end}' \
    | awk -v v="${version}" '$2 == v {print $1}' | head -1
}

# Wait until the CSV with the given version is Succeeded (timeout in
# minutes). A Failed phase is not terminal: OLM moves a CSV back to
# Pending/Installing after transient failures (e.g. InstallCheckFailed or
# ComponentUnhealthy while the deployment is slow to become available on a
# small CRC node), so it is only logged and the timeout decides. oc wait
# cannot be used directly because the CSV name is only known once it exists.
wait_csv_succeeded() {
  local version="$1"
  local timeout="$2"
  local waited=0 interval=10
  local name status last_status=""
  echo "Waiting for CSV ${package}.v${version} to be Succeeded (timeout ${timeout}m) ..."
  while [[ ${waited} -lt $((timeout * 60)) ]]; do
    name=$(csv_name_by_version "${version}")
    if [[ -n "${name}" ]]; then
      status=$("${command}" get csv "${name}" -n "${namespace}" \
        -o 'jsonpath={.status.phase}/{.status.reason}' || true)
      if [[ "${status%%/*}" == "Succeeded" ]]; then
        echo "CSV ${name} is Succeeded"
        return 0
      fi
      if [[ "${status}" != "${last_status}" ]]; then
        echo "CSV ${name} phase/reason: ${status}"
        last_status="${status}"
      fi
    fi
    sleep "${interval}"
    waited=$((waited + interval))
  done
  echo "ERROR: CSV ${package}.v${version} not Succeeded within ${timeout}m (last phase/reason: ${last_status:-<none>})" >&2
  return 1
}

# Wait until the Subscription references an InstallPlan other than
# <previous> that is awaiting approval (timeout in minutes), and print its
# name on stdout — the only stdout output, as callers capture it. The
# Subscription status always points at the plan for the current resolution
# step, so this identifies the right plan even though completed plans linger
# after upgrades (the same approach OLM's own e2e tests use to detect
# upgrades).
wait_installplan_requires_approval() {
  local previous="$1"
  local timeout="$2"
  local waited=0 interval=10
  local name phase
  echo "Waiting for a new InstallPlan to require approval (timeout ${timeout}m) ..." >&2
  while [[ ${waited} -lt $((timeout * 60)) ]]; do
    name=$("${command}" get subscription sail-operator -n "${namespace}" \
      -o 'jsonpath={.status.installPlanRef.name}' 2>/dev/null || true)
    if [[ -n "${name}" && "${name}" != "${previous}" ]]; then
      phase=$("${command}" get installplan "${name}" -n "${namespace}" \
        -o 'jsonpath={.status.phase}' 2>/dev/null || true)
      if [[ "${phase}" == "RequiresApproval" ]]; then
        echo "${name}"
        return 0
      fi
    fi
    sleep "${interval}"
    waited=$((waited + interval))
  done
  echo "ERROR: no InstallPlan requiring approval within ${timeout}m" >&2
  return 1
}

approve_installplan() {
  local name="$1"
  echo "Approving installplan/${name} ..."
  "${command}" patch "installplan/${name}" -n "${namespace}" --type merge \
    -p '{"spec":{"approved":true}}'
}

dump_olm_status() {
  echo "=== OLM status ==="
  "${command}" get subscription,installplan,csv -n "${namespace}" -o wide || true
  "${command}" describe subscription sail-operator -n "${namespace}" || true
  "${command}" describe installplan -n "${namespace}" || true
  "${command}" describe csv -n "${namespace}" || true
  "${command}" get events -n "${namespace}" --sort-by='.lastTimestamp' | tail -30 || true
}

install_operator_olm() {
  echo "::group::Install operator via OLM (CatalogSource + Subscription)"

  # OLM registry pods don't satisfy the restricted:latest PodSecurity policy
  # that recent OCP enforces by default on new namespaces (same workaround as
  # the --olm mode of common-operator-integ-suite.sh).
  "${command}" apply -f - <<EOF
apiVersion: v1
kind: Namespace
metadata:
  name: ${namespace}
  labels:
    pod-security.kubernetes.io/enforce: privileged
    pod-security.kubernetes.io/warn: privileged
    pod-security.kubernetes.io/audit: privileged
---
apiVersion: operators.coreos.com/v1alpha1
kind: CatalogSource
metadata:
  name: ${catalog_source}
  namespace: ${namespace}
spec:
  sourceType: grpc
  image: ${catalog_img}
  displayName: Sail Operator Test Catalog
  publisher: sail-operator
---
apiVersion: operators.coreos.com/v1
kind: OperatorGroup
metadata:
  name: sail-operator-og
  namespace: ${namespace}
spec: {}
EOF

  # 15m: OLM's catalog operator can take several minutes to place the registry
  # pod on a small CRC node (a run was observed where the pod sat unscheduled
  # for ~4.5m while the image itself pulled in under 5s), which exhausts a
  # shorter timeout just before the source turns READY.
  echo "Waiting for CatalogSource ${catalog_source} to be READY ..."
  if ! "${command}" wait "catalogsource/${catalog_source}" -n "${namespace}" \
    --for 'jsonpath={.status.connectionState.lastObservedState}=READY' --timeout=15m; then
    echo "ERROR: CatalogSource not READY; dumping status for diagnosis"
    "${command}" describe catalogsource "${catalog_source}" -n "${namespace}" || true
    "${command}" get pods -n "${namespace}" -o wide || true
    "${command}" describe pods -n "${namespace}" || true
    return 1
  fi

  if [[ -n "${upgrade_from_version}" ]]; then
    # Upgrade scenario: install the previous version first, then upgrade
    # through the catalog's replaces edge. The Subscription stays on manual
    # approval; OLM creates a distinct InstallPlan for each resolution step
    # (initial install, then the upgrade), and both are approved explicitly
    # below — patching the Subscription to automatic would NOT approve the
    # already-created upgrade InstallPlan. If the replaces edge is broken,
    # the upgrade plan never resolves and the wait below times out.
    "${command}" apply -f - <<EOF
apiVersion: operators.coreos.com/v1alpha1
kind: Subscription
metadata:
  name: sail-operator
  namespace: ${namespace}
spec:
  channel: ${channel}
  name: ${package}
  source: ${catalog_source}
  sourceNamespace: ${namespace}
  startingCSV: ${package}.v${upgrade_from_version}
  installPlanApproval: Manual
EOF

    if ! installplan=$(wait_installplan_requires_approval "" 5); then
      echo "ERROR: no InstallPlan requiring approval for the initial install; dumping OLM status"
      dump_olm_status
      return 1
    fi
    approve_installplan "${installplan}"

    if ! wait_csv_succeeded "${upgrade_from_version}" 15; then
      dump_olm_status
      return 1
    fi

    echo "Waiting for the upgrade InstallPlan of ${package}.v${operator_version} to require approval ..."
    if ! installplan=$(wait_installplan_requires_approval "${installplan}" 15); then
      echo "ERROR: the upgrade to ${package}.v${operator_version} did not resolve; the replaces edge of the catalog is likely broken" >&2
      dump_olm_status
      return 1
    fi
    approve_installplan "${installplan}"

    if ! wait_csv_succeeded "${operator_version}" 15; then
      dump_olm_status
      return 1
    fi
  else
    # Fresh install of the channel head.
    "${command}" apply -f - <<EOF
apiVersion: operators.coreos.com/v1alpha1
kind: Subscription
metadata:
  name: sail-operator
  namespace: ${namespace}
spec:
  channel: ${channel}
  name: ${package}
  source: ${catalog_source}
  sourceNamespace: ${namespace}
  installPlanApproval: Automatic
EOF

    if ! wait_csv_succeeded "${operator_version}" 15; then
      dump_olm_status
      return 1
    fi
  fi

  # The OLM deployment name comes from the installed CSV (identical to the
  # helm deployment name today, but read it so a divergence fails loudly
  # instead of timing out in the test suite).
  csv_name=$(csv_name_by_version "${operator_version}")
  deployment_name=$("${command}" get csv "${csv_name}" -n "${namespace}" \
    -o 'jsonpath={.spec.install.spec.deployments[0].name}')
  echo "OLM installed deployment: ${deployment_name}"
  DEPLOYMENT_NAME="${deployment_name}"

  if ! "${command}" wait --for=condition=available "deployment/${deployment_name}" \
    -n "${namespace}" --timeout=10m; then
    echo "ERROR: operator deployment/${deployment_name} not Available"
    "${command}" describe "deployment/${deployment_name}" -n "${namespace}" || true
    "${command}" describe pods -n "${namespace}" || true
    return 1
  fi

  echo "::endgroup::"
}

run_e2e() {
  local name="$1"
  local filter="$2"
  local artifacts_dir="$3"

  mkdir -p "${artifacts_dir}"
  echo "::group::OLM E2E ${name} (filter=${filter})"

  set +e
  docker run --rm \
    --network=host \
    --privileged \
    -v "${workspace}":/work \
    -v "${HOME}/.kube":/root/.kube \
    -v "${artifacts_dir}":/tmp/artifacts \
    -e KUBECONFIG=/root/.kube/config \
    -e HUB=quay.io/sail-dev \
    -e TAG="${operator_tag}" \
    -e CI=true \
    -e BUILD_WITH_CONTAINER=0 \
    -e SKIP_BUILD=true \
    -e SKIP_DEPLOY=true \
    -e SKIP_CLEANUP=true \
    -e NAMESPACE="${namespace}" \
    -e DEPLOYMENT_NAME="${DEPLOYMENT_NAME}" \
    -e XDG_CACHE_HOME=/tmp/cache \
    -e ARTIFACTS=/tmp/artifacts \
    -e ISTIOD_MEMORY_REQUEST=128Mi \
    -e CNI_MEMORY_REQUEST=40Mi \
    -e ZTUNNEL_MEMORY_REQUEST=64Mi \
    -e PROXY_MEMORY_REQUEST=64Mi \
    -e E2E_VERSIONS_LIMIT=1 \
    -e DEFAULT_TEST_TIMEOUT=300 \
    -e OPERATOR_DEPLOY_TIMEOUT=10m \
    -e OPERATOR_MEMORY_REQUEST=32Mi \
    -e OPERATOR_MEMORY_LIMIT=256Mi \
    -e OPERATOR_CPU_REQUEST=10m \
    -e OPERATOR_CPU_LIMIT=200m \
    -e "GINKGO_LABEL_FILTER=${filter}" \
    "${build_image}" \
    bash -c "git config --global --add safe.directory /work && cd /work && make test.e2e.ocp"
  local rc=$?
  set -e

  echo "::endgroup::"
  return "${rc}"
}

# Tier -> ginkgo label filter. smoke matches the smoke tier of crc-e2e-ci.sh:
# basic mesh installation and reconciliation against the OLM-deployed
# operator. Unlike crc-e2e-ci.sh (main-only), this workflow also runs from
# release branches, whose specs predate the 'crc' label, so the filter selects
# the same three suites (operator, sidecar, ambient) by their stable labels;
# on main this is the same set as 'crc && smoke' (the only crc-labeled smoke
# specs), and monitoring smoke is excluded on both.
case "${tier}" in
  smoke)
    filter='smoke && (operator || sidecar || ambient) && !tls-profile'
    ;;
  *)
    echo "ERROR: unknown tier '${tier}' (supported: smoke)" >&2
    exit 1
    ;;
esac

install_operator_olm
run_e2e "${tier}" "${filter}" "${artifacts_root}/${tier}"
