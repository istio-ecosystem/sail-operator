//go:build integration

// Copyright Istio Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package integration

import (
	"context"
	"io/fs"
	"sync"

	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	"helm.sh/helm/v4/pkg/release"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// chartApplyCounter counts the Helm renders and applies a reconciler performs, so that tests
// can assert on work that is otherwise invisible from the cluster: skipping an apply that
// would have changed nothing leaves exactly the same resources behind as performing it.
type chartApplyCounter struct {
	helm.ChartReconciler

	mu       sync.Mutex
	installs int
}

func newChartApplyCounter(delegate helm.ChartReconciler) *chartApplyCounter {
	return &chartApplyCounter{ChartReconciler: delegate}
}

func (c *chartApplyCounter) UpgradeOrInstallChart(ctx context.Context, resourceFS fs.FS, chartPath string, values helm.Values,
	namespace, releaseName string, ownerReference *metav1.OwnerReference,
) (release.Releaser, error) {
	c.mu.Lock()
	c.installs++
	c.mu.Unlock()
	return c.ChartReconciler.UpgradeOrInstallChart(ctx, resourceFS, chartPath, values, namespace, releaseName, ownerReference)
}

func (c *chartApplyCounter) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.installs
}
