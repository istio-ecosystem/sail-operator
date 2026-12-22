#!/bin/bash
# shellcheck disable=SC2034 # this file is only meant to be sourced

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

# Shared configuration describing where the Istio operand images come from.
# Sourced by hack/download-charts.sh, which points the charts at the right registry,
# and by hack/mirror-istio-images.sh, which populates the mirror.
#
# Istio only publishes images to Docker Hub, which we can't pull from at runtime, and
# registry.istio.io/release was shut down on 2026-12-16, so the images of every
# installable version are mirrored to MIRROR_HUB.

# Registry the mirrored images are copied from.
SOURCE_HUB=${SOURCE_HUB:-"docker.io/istio"}

# Registry holding the mirrored images.
MIRROR_HUB=${MIRROR_HUB:-"quay.io/sail-dev"}

# Operand images referenced by the Istio charts.
ISTIO_IMAGES=(pilot proxyv2 install-cni ztunnel)

# Tag suffixes for the image variants Istio publishes. The empty suffix is the default
# variant; the others are selected through .values.global.variant, which the ambient
# profile sets to distroless, so they have to be mirrored too.
# Add `-debug`` variants or additional options here if required.
ISTIO_IMAGE_VARIANTS=("" "-distroless")
