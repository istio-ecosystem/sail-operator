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
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"istio.io/istio/pkg/log"
)

type Values map[string]any

// GetBool returns the bool value of a nested field.
// Returns false if value is not found and an error if not a bool.
func (h *Values) GetBool(key string) (bool, bool, error) {
	return unstructured.NestedBool(*h, toKeys(key)...)
}

// Set sets the value of a nested field to a deep copy of the value provided.
// Returns an error if value cannot be set because one of the nesting levels is not a map[string]any.
func (h *Values) Set(key string, val any) error {
	return unstructured.SetNestedField(*h, val, toKeys(key)...)
}

// Set sets the value of a nested string slice to the value provided.
// Returns an error if value cannot be set because one of the nesting levels is not a map[string]any.
func (h *Values) SetStringSlice(key string, val []string) error {
	return unstructured.SetNestedStringSlice(*h, val, toKeys(key)...)
}

// SetIfAbsent sets the value of a nested field to a deep copy of the value
// provided if the field does not exist.
func (h *Values) SetIfAbsent(key string, val any) error {
	if _, found, err := unstructured.NestedFieldNoCopy(*h, toKeys(key)...); err != nil {
		return fmt.Errorf("failed to get value %s: %w", key, err)
	} else if !found {
		if err := h.Set(key, val); err != nil {
			return fmt.Errorf("failed to set value %s: %w", key, err)
		}
	}
	return nil
}

func toKeys(key string) []string {
	return strings.Split(key, ".")
}

func FromValues(values any) (Values, error) {
	var obj Values
	data, err := json.Marshal(values)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal values: %w", err)
	}
	if err = json.Unmarshal(data, &obj); err != nil {
		return nil, fmt.Errorf("failed to unmarshal values: %w", err)
	}
	return obj, nil
}

func ToValues[V any](helmValues Values, values V) (V, error) {
	data, err := json.Marshal(helmValues)
	if err != nil {
		return values, fmt.Errorf("failed to marshal Values struct: %w", err)
	}

	decoder := json.NewDecoder(strings.NewReader(string(data)))
	err = decoder.Decode(&values)
	if err != nil {
		return values, fmt.Errorf("failed to unmarshal into Values struct: %w:\n%v", err, string(data))
	}

	roundTripped, err := FromValues(values)
	if err != nil {
		return values, fmt.Errorf("failed to convert Values struct: %w", err)
	}

	if dropped := DroppedKeys(helmValues, roundTripped, ""); len(dropped) > 0 {
		sort.Strings(dropped)
		log.Warnf("ToValues: the following Helm value keys were dropped during conversion to typed struct "+
			"(they have no matching field in the Go type): %v", dropped)
	}

	return values, nil
}

// DroppedKeys recursively compares original with roundTripped and returns the
// dot-separated key paths present in original but missing from roundTripped.
func DroppedKeys(original, roundTripped Values, prefix string) []string {
	var dropped []string
	for key, val := range original {
		fullKey := prefix + key
		rtVal, exists := roundTripped[key]
		if !exists {
			dropped = append(dropped, fullKey)
			continue
		}
		if origMap, ok := val.(map[string]any); ok {
			if rtMap, ok := rtVal.(map[string]any); ok {
				dropped = append(dropped, DroppedKeys(Values(origMap), Values(rtMap), fullKey+".")...)
			}
		}
	}
	return dropped
}
