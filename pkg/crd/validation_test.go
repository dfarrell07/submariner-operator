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

package crd_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"k8s.io/apiextensions-apiserver/pkg/apis/apiextensions"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apiextensions-apiserver/pkg/apiserver/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/yaml"
)

func TestGeneratedCRDs(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "deploy", "crds", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	if len(files) == 0 {
		t.Fatal("no generated CRDs found")
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}

			var crd apiextensionsv1.CustomResourceDefinition
			if err := yaml.UnmarshalStrict(data, &crd); err != nil {
				t.Fatal(err)
			}

			if len(crd.Spec.Versions) == 0 {
				t.Fatal("CRD has no versions")
			}

			for i, version := range crd.Spec.Versions {
				path := field.NewPath("spec", "versions").Index(i).Child("schema", "openAPIV3Schema")
				validateVersionSchema(t, path, version.Schema)
			}
		})
	}
}

func validateVersionSchema(t *testing.T, path *field.Path, versionSchema *apiextensionsv1.CustomResourceValidation) {
	t.Helper()

	if versionSchema == nil || versionSchema.OpenAPIV3Schema == nil {
		t.Fatalf("%s is missing", path)
	}

	var internal apiextensions.JSONSchemaProps
	if err := apiextensionsv1.Convert_v1_JSONSchemaProps_To_apiextensions_JSONSchemaProps(
		versionSchema.OpenAPIV3Schema, &internal, nil,
	); err != nil {
		t.Fatal(err)
	}

	structural, err := schema.NewStructural(&internal)
	if err != nil {
		t.Fatal(err)
	}

	if errs := schema.ValidateStructural(path, structural); len(errs) != 0 {
		t.Error(errs.ToAggregate())
	}

	validateListMapKeys(t, structural)
}

// The API server also rejects a list-map key that is neither required nor defaulted (kubernetes/kubernetes#142927).
func validateListMapKeys(t *testing.T, structural *schema.Structural) {
	t.Helper()

	visitor := schema.Visitor{
		Structural: func(node *schema.Structural) bool {
			if node.XListType == nil || *node.XListType != "map" || node.Items == nil {
				return false
			}

			for _, key := range node.XListMapKeys {
				property, exists := node.Items.Properties[key]
				required := node.Items.ValueValidation != nil && slices.Contains(node.Items.ValueValidation.Required, key)

				if !exists || (!required && property.Default.Object == nil) {
					t.Errorf("list-map key %q must be a required item property or have a default", key)
				}
			}

			return false
		},
	}
	visitor.Visit(structural)
}
