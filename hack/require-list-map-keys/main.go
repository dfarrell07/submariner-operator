/*
SPDX-License-Identifier: Apache-2.0

Copyright Contributors to the Submariner project.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"sigs.k8s.io/yaml"
)

type schema = map[string]any

func main() {
	for _, file := range os.Args[1:] {
		if err := fixCRD(file); err != nil {
			log.Fatalf("%q: %q", file, err) // #nosec G706 -- Quoting escapes control characters in both fields.
		}
	}
}

func fixCRD(file string) error {
	file = filepath.Clean(file)

	data, err := os.ReadFile(file) // #nosec G703 -- The generator is explicitly given the files to patch.
	if err != nil {
		return fmt.Errorf("read CRD: %w", err)
	}

	var document map[string]any
	if err := yaml.Unmarshal(data, &document, func(decoder *json.Decoder) *json.Decoder {
		decoder.UseNumber()

		return decoder
	}); err != nil {
		return fmt.Errorf("decode CRD: %w", err)
	}

	changed := false
	spec, _ := document["spec"].(map[string]any)
	versions, _ := spec["versions"].([]any)

	for _, version := range versions {
		version, _ := version.(map[string]any)
		validation, _ := version["schema"].(map[string]any)
		root, _ := validation["openAPIV3Schema"].(schema)
		changed = requireListMapKeys(root) || changed
	}

	if !changed {
		return nil
	}

	output, err := yaml.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode CRD: %w", err)
	}

	if separator := []byte("---\n"); bytes.HasPrefix(data, separator) {
		output = append(separator, output...)
	}

	if err := os.WriteFile(file, output, 0o600); err != nil {
		return fmt.Errorf("write CRD: %w", err)
	}

	return nil
}

func requireListMapKeys(node schema) bool {
	items, _ := node["items"].(schema)
	additionalProperties, _ := node["additionalProperties"].(schema)
	changed := requireListMapKeysInItems(node, items)

	if items != nil {
		changed = requireListMapKeys(items) || changed
	}

	if additionalProperties != nil {
		changed = requireListMapKeys(additionalProperties) || changed
	}

	properties, _ := node["properties"].(map[string]any)
	for _, property := range properties {
		property, _ := property.(schema)
		changed = requireListMapKeys(property) || changed
	}

	return changed
}

func requireListMapKeysInItems(node, items schema) bool {
	if node["type"] != "array" || node["x-kubernetes-list-type"] != "map" {
		return false
	}

	keys, _ := node["x-kubernetes-list-map-keys"].([]any)
	required, _ := items["required"].([]any)
	properties, _ := items["properties"].(map[string]any)
	originalLength := len(required)

	for _, key := range keys {
		name, ok := key.(string)
		if !ok {
			continue
		}

		property, _ := properties[name].(schema)
		if property != nil && property["default"] == nil && !slices.Contains(required, key) {
			required = append(required, name)
		}
	}

	if len(required) == originalLength {
		return false
	}

	items["required"] = required

	return true
}
