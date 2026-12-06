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


package helm

import (
	"sync"
	"testing"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
)

func TestToRESTConfigReturnsCopy(t *testing.T) {
	getter := NewRESTClientGetter(&rest.Config{Host: "https://example.com"})

	cfg, err := getter.ToRESTConfig()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	// kubectl's ClientForMapping modifies the returned config this way
	cfg.GroupVersion = &schema.GroupVersion{Group: "apps", Version: "v1"}
	cfg.APIPath = "/apis"

	again, err := getter.ToRESTConfig()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if again == cfg {
		t.Fatal("expected ToRESTConfig to return a new config on each call")
	}
	if again.GroupVersion != nil || again.APIPath != "" {
		t.Fatalf("expected a pristine config, got GroupVersion=%v APIPath=%q", again.GroupVersion, again.APIPath)
	}
	if again.Host != "https://example.com" {
		t.Fatalf("expected Host to be preserved, got %q", again.Host)
	}
}

// Run with -race: before the fix, concurrent callers wrote to the same config.
func TestToRESTConfigConcurrentModification(t *testing.T) {
	getter := NewRESTClientGetter(&rest.Config{Host: "https://example.com"})
	groups := []string{"", "apps", "rbac.authorization.k8s.io", "autoscaling"}

	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func(group string) {
			defer wg.Done()
			cfg, err := getter.ToRESTConfig()
			if err != nil {
				t.Errorf("expected no error, got: %v", err)
				return
			}
			cfg.GroupVersion = &schema.GroupVersion{Group: group, Version: "v1"}
			if cfg.GroupVersion.Group != group {
				t.Errorf("expected group %q, got %q", group, cfg.GroupVersion.Group)
			}
		}(groups[i%len(groups)])
	}
	wg.Wait()
}
