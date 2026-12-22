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

package install

import (
	"testing"

	"github.com/istio-ecosystem/sail-operator/pkg/config"
	. "github.com/onsi/gomega"
)

func TestDefaultImageDigests(t *testing.T) {
	g := NewWithT(t)

	digests := DefaultImageDigests()
	g.Expect(digests).NotTo(BeEmpty())

	for ver, imgCfg := range digests {
		g.Expect(ver).To(HavePrefix("v"))
		g.Expect(imgCfg.IstiodImage).NotTo(BeEmpty())
		g.Expect(imgCfg.ProxyImage).NotTo(BeEmpty())
		g.Expect(imgCfg.CNIImage).NotTo(BeEmpty())
		g.Expect(imgCfg.ZTunnelImage).NotTo(BeEmpty())
	}
}

func TestInitDefaultImageDigests(t *testing.T) {
	g := NewWithT(t)

	orig := config.Config.ImageDigests
	defer func() {
		config.Config.ImageDigests = orig
	}()

	t.Run("nil config initializes all defaults", func(t *testing.T) {
		config.Config.ImageDigests = nil
		InitDefaultImageDigests()

		expected := DefaultImageDigests()
		g.Expect(config.Config.ImageDigests).To(Equal(expected))
	})

	t.Run("existing entries are preserved", func(t *testing.T) {
		custom := config.IstioImageConfig{
			IstiodImage:  "custom-pilot:1.0",
			ProxyImage:   "custom-proxy:1.0",
			CNIImage:     "custom-cni:1.0",
			ZTunnelImage: "custom-ztunnel:1.0",
		}
		// Pick a version known to exist in defaults
		defaults := DefaultImageDigests()
		var sampleVer string
		for v := range defaults {
			sampleVer = v
			break
		}

		config.Config.ImageDigests = map[string]config.IstioImageConfig{
			sampleVer: custom,
			"v99.0.0": custom,
		}

		InitDefaultImageDigests()

		// sampleVer must retain its custom value, not default value
		g.Expect(config.Config.ImageDigests[sampleVer]).To(Equal(custom))
		g.Expect(config.Config.ImageDigests["v99.0.0"]).To(Equal(custom))

		// Other default versions must be populated
		for v, defImg := range defaults {
			if v != sampleVer {
				g.Expect(config.Config.ImageDigests[v]).To(Equal(defImg))
			}
		}
	})
}
