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
	"reflect"
	"sort"
	"testing"
)

func TestSet(t *testing.T) {
	tests := []struct {
		name      string
		input     Values
		key       string
		val       string
		expected  Values
		expectErr bool
	}{
		{
			name: "Valid Key",
			input: Values{
				"foo": map[string]any{
					"bar": "baz",
				},
			},
			key: "foo.bar",
			val: "newVal",
			expected: Values{
				"foo": map[string]any{
					"bar": "newVal",
				},
			},
		},
		{
			name: "Non-Existent Key",
			input: Values{
				"foo": map[string]any{
					"bar": "baz",
				},
			},
			key: "foo.baz",
			val: "newVal",
			expected: Values{
				"foo": map[string]any{
					"bar": "baz",
					"baz": "newVal",
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.input.Set(test.key, test.val)
			if test.expectErr {
				if err == nil {
					t.Errorf("Expected an error, but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, but got an error: %v", err)
				}
				if !reflect.DeepEqual(test.input, test.expected) {
					t.Errorf("Expected %v, but got %v", test.expected, test.input)
				}
			}
		})
	}
}

func TestSetIfAbsent(t *testing.T) {
	tests := []struct {
		name      string
		input     Values
		key       string
		val       string
		expected  Values
		expectErr bool
	}{
		{
			name: "Key Exists",
			input: Values{
				"foo": map[string]any{
					"bar": "baz",
				},
			},
			key: "foo.bar",
			val: "newVal",
			expected: Values{
				"foo": map[string]any{
					"bar": "baz",
				},
			},
		},
		{
			name: "New Key",
			input: Values{
				"foo": map[string]any{
					"bar": "baz",
				},
			},
			key: "foo.baz",
			val: "newVal",
			expected: Values{
				"foo": map[string]any{
					"bar": "baz",
					"baz": "newVal",
				},
			},
		},
		{
			name:      "Key Exists, but is not a map",
			input:     Values{"foo": "bar"},
			key:       "foo.baz",
			val:       "newVal",
			expectErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.input.SetIfAbsent(test.key, test.val)
			if test.expectErr {
				if err == nil {
					t.Errorf("Expected an error, but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, but got an error: %v", err)
				}
				if !reflect.DeepEqual(test.input, test.expected) {
					t.Errorf("Expected %v, but got %v", test.expected, test.input)
				}
			}
		})
	}
}

func TestDroppedKeys(t *testing.T) {
	tests := []struct {
		name         string
		original     Values
		roundTripped Values
		expected     []string
	}{
		{
			name: "no dropped keys",
			original: Values{
				"foo": "bar",
				"baz": float64(42),
			},
			roundTripped: Values{
				"foo": "bar",
				"baz": float64(42),
			},
			expected: nil,
		},
		{
			name: "top-level key dropped",
			original: Values{
				"known":   "value",
				"unknown": "dropped",
			},
			roundTripped: Values{
				"known": "value",
			},
			expected: []string{"unknown"},
		},
		{
			name: "nested key dropped",
			original: Values{
				"global": map[string]any{
					"hub":           "docker.io/istio",
					"unknownNested": "dropped",
				},
			},
			roundTripped: Values{
				"global": map[string]any{
					"hub": "docker.io/istio",
				},
			},
			expected: []string{"global.unknownNested"},
		},
		{
			name: "deeply nested key dropped",
			original: Values{
				"global": map[string]any{
					"proxy": map[string]any{
						"image":   "proxyv2",
						"unknown": "dropped",
					},
				},
			},
			roundTripped: Values{
				"global": map[string]any{
					"proxy": map[string]any{
						"image": "proxyv2",
					},
				},
			},
			expected: []string{"global.proxy.unknown"},
		},
		{
			name: "multiple dropped keys at different levels",
			original: Values{
				"topUnknown": "dropped",
				"global": map[string]any{
					"hub":           "docker.io/istio",
					"nestedUnknown": "dropped",
				},
			},
			roundTripped: Values{
				"global": map[string]any{
					"hub": "docker.io/istio",
				},
			},
			expected: []string{"global.nestedUnknown", "topUnknown"},
		},
		{
			name:         "both empty",
			original:     Values{},
			roundTripped: Values{},
			expected:     nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := DroppedKeys(test.original, test.roundTripped, "")
			sort.Strings(got)
			if !reflect.DeepEqual(got, test.expected) {
				t.Errorf("DroppedKeys() = %v, want %v", got, test.expected)
			}
		})
	}
}

type testStruct struct {
	Name  string `json:"name,omitempty"`
	Value int    `json:"value,omitempty"`
}

func TestToValuesWithUnknownKeys(t *testing.T) {
	input := Values{
		"name":    "test",
		"value":   float64(42),
		"unknown": "should be dropped",
	}

	result, err := ToValues(input, testStruct{})
	if err != nil {
		t.Fatalf("ToValues returned error: %v", err)
	}

	if result.Name != "test" {
		t.Errorf("expected Name='test', got %q", result.Name)
	}
	if result.Value != 42 {
		t.Errorf("expected Value=42, got %d", result.Value)
	}

	roundTripped, err := FromValues(result)
	if err != nil {
		t.Fatalf("FromValues returned error: %v", err)
	}
	dropped := DroppedKeys(input, roundTripped, "")
	if len(dropped) != 1 || dropped[0] != "unknown" {
		t.Errorf("expected dropped=[unknown], got %v", dropped)
	}
}

func TestToValuesNoUnknownKeys(t *testing.T) {
	input := Values{
		"name":  "test",
		"value": float64(42),
	}

	result, err := ToValues(input, testStruct{})
	if err != nil {
		t.Fatalf("ToValues returned error: %v", err)
	}

	roundTripped, err := FromValues(result)
	if err != nil {
		t.Fatalf("FromValues returned error: %v", err)
	}
	dropped := DroppedKeys(input, roundTripped, "")
	if len(dropped) != 0 {
		t.Errorf("expected no dropped keys, got %v", dropped)
	}

	if result.Name != "test" || result.Value != 42 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestFromValues(t *testing.T) {
	t.Run("valid struct", func(t *testing.T) {
		got, err := FromValues(testStruct{Name: "test", Value: 42})
		if err != nil {
			t.Fatalf("FromValues returned unexpected error: %v", err)
		}
		if got["name"] != "test" || got["value"] != float64(42) {
			t.Errorf("unexpected Values: %v", got)
		}
	})

	t.Run("unmarshalable input returns error", func(t *testing.T) {
		_, err := FromValues(make(chan int))
		if err == nil {
			t.Fatal("expected error for unmarshalable input, got nil")
		}
	})

	t.Run("non-object JSON input returns error", func(t *testing.T) {
		_, err := FromValues("not-an-object")
		if err == nil {
			t.Fatal("expected error for non-object input, got nil")
		}
	})
}
