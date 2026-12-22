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

package watches

import (
	"github.com/istio-ecosystem/sail-operator/pkg/revision"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

func PodReferencesRevision() ShouldReconcileFunc {
	return func(oldObj, newObj client.Object) bool {
		oldPod, newPod, arePods := asPods(oldObj, newObj)
		if !arePods {
			return true
		}
		return referencesRevision(oldPod) || referencesRevision(newPod)
	}
}

func PodRevisionChanges() ShouldReconcileFunc {
	return func(oldObj, newObj client.Object) bool {
		oldPod, newPod, arePods := asPods(oldObj, newObj)
		if !arePods {
			return true
		}
		return revision.GetInjectedRevisionFromPod(oldPod.GetAnnotations()) !=
			revision.GetInjectedRevisionFromPod(newPod.GetAnnotations()) ||
			revision.GetReferencedRevisionFromPod(oldPod.GetLabels()) !=
				revision.GetReferencedRevisionFromPod(newPod.GetLabels())
	}
}

func PodTerminationChanges() ShouldReconcileFunc {
	return func(oldObj, newObj client.Object) bool {
		oldPod, newPod, arePods := asPods(oldObj, newObj)
		if !arePods {
			return true
		}
		return isTerminal(oldPod) != isTerminal(newPod)
	}
}

func asPods(oldObj, newObj client.Object) (oldPod, newPod *corev1.Pod, arePods bool) {
	oldPod, oldIsPod := oldObj.(*corev1.Pod)
	newPod, newIsPod := newObj.(*corev1.Pod)
	return oldPod, newPod, oldIsPod && newIsPod
}

func referencesRevision(pod *corev1.Pod) bool {
	return revision.GetInjectedRevisionFromPod(pod.GetAnnotations()) != "" ||
		revision.GetReferencedRevisionFromPod(pod.GetLabels()) != ""
}

func isTerminal(pod *corev1.Pod) bool {
	return pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed
}

func IgnoreTerminalPodDeletes() predicate.Funcs {
	return predicate.Funcs{
		DeleteFunc: func(e event.DeleteEvent) bool {
			if e.DeleteStateUnknown {
				return true
			}
			pod, isPod := e.Object.(*corev1.Pod)
			if !isPod {
				return true
			}
			return !isTerminal(pod)
		},
	}
}
