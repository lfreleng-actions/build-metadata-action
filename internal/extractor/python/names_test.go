// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Linux Foundation

package python

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDistributionName covers the normalisation the packaging
// specifications give the name part of a wheel or sdist file name.
func TestDistributionName(t *testing.T) {
	tests := []struct {
		name     string
		declared string
		want     string
	}{
		{name: "dashes", declared: "python-nss-ng", want: "python_nss_ng"},
		{name: "already in form", declared: "pull_request_fixer", want: "pull_request_fixer"},
		{name: "no separator", declared: "requests", want: "requests"},
		{name: "capitals", declared: "Flask-SQLAlchemy", want: "flask_sqlalchemy"},
		{name: "dots", declared: "ruamel.yaml.clib", want: "ruamel_yaml_clib"},
		{name: "a run of separators", declared: "a-._b__c", want: "a_b_c"},
		{name: "digits", declared: "Py7zr-2", want: "py7zr_2"},
		{name: "empty", declared: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, distributionName(tt.declared))
		})
	}
}

// TestPackageName_SameFromEveryReader asserts that pyproject.toml, in
// its [project] and [tool.poetry] tables, setup.cfg and setup.py all
// report the declared name unchanged, package_name in the form built
// files use, and project_match_package as the two compared.
func TestPackageName_SameFromEveryReader(t *testing.T) {
	readers := map[string]func(name string) map[string]string{
		"pyproject.toml project": func(name string) map[string]string {
			return map[string]string{"pyproject.toml": "[project]\nname = \"" + name + "\"\nversion = \"1.0.0\"\n"}
		},
		"pyproject.toml poetry": func(name string) map[string]string {
			return map[string]string{"pyproject.toml": "[tool.poetry]\nname = \"" + name + "\"\nversion = \"1.0.0\"\n"}
		},
		"setup.cfg": func(name string) map[string]string {
			return map[string]string{"setup.cfg": "[metadata]\nname = " + name + "\nversion = 1.0.0\n"}
		},
		"setup.py": func(name string) map[string]string {
			return map[string]string{"setup.py": "from setuptools import setup\nsetup(name=\"" + name + "\", version=\"1.0.0\")\n"}
		},
	}
	names := []struct {
		declared string
		want     string
		match    bool
	}{
		{declared: "example-package", want: "example_package", match: false},
		{declared: "example_package", want: "example_package", match: true},
		{declared: "Example.Package", want: "example_package", match: false},
		{declared: "Example", want: "example", match: false},
		{declared: "example", want: "example", match: true},
	}

	for reader, files := range readers {
		for _, tt := range names {
			t.Run(reader+"/"+tt.declared, func(t *testing.T) {
				metadata, err := NewExtractor().Extract(createTempProject(t, files(tt.declared)))
				require.NoError(t, err)
				assert.Equal(t, tt.declared, metadata.Name)
				assert.Equal(t, tt.want, metadata.LanguageSpecific["package_name"])
				assert.Equal(t, tt.match, metadata.LanguageSpecific["project_match_package"])
			})
		}
	}
}
