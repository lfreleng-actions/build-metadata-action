// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 Copilot <223556219+Copilot@users.noreply.github.com>

package java

import (
	"strings"
	"testing"
)

func gradleVersionFuzzContract(src string, kotlin bool, value string, kind scriptVersionKind) bool {
	if kind != scriptVersionLiteral && value != "" {
		return false
	}
	if kind == scriptVersionLiteral &&
		(!strings.Contains(src, value) || strings.ContainsAny(value, "\n$\\")) {
		return false
	}

	commentedValue, commentedKind := readGradleScriptVersion("// x\n"+src, kotlin)
	if value != commentedValue || kind != commentedKind {
		return false
	}

	if !strings.Contains(src, "*/") {
		_, unterminatedKind := readGradleScriptVersion("/*"+src, kotlin)
		if unterminatedKind != scriptVersionComputed {
			return false
		}
	}
	return true
}

func TestGradleVersionFuzzOracleRejectsWrongResult(t *testing.T) {
	if gradleVersionFuzzContract(`version = "1.2.3"`, false, "9.9.9", scriptVersionLiteral) {
		t.Fatal("Gradle version oracle accepted a literal absent from the source")
	}
}

func FuzzGradleScriptVersion(f *testing.F) {
	for _, seed := range []struct {
		src    string
		kotlin bool
	}{
		{`version '1.2.3'`, false},
		{`version = "2.0.0"`, true},
		{`version '1.0.0'`, false},
		{`version = "1.0.0"`, true},
		{`// version = "0.0.1"` + "\n" + `version = "4.5.6"`, false},
		{`version = "$computed"`, true},
		{`/* unterminated`, false},
	} {
		f.Add(seed.src, seed.kotlin)
	}

	f.Fuzz(func(t *testing.T, src string, kotlin bool) {
		value, kind := readGradleScriptVersion(src, kotlin)
		if !gradleVersionFuzzContract(src, kotlin, value, kind) {
			t.Fatalf("Gradle version contract failed for kotlin=%t, source=%q, result=%q, kind=%d",
				kotlin, src, value, kind)
		}
	})
}
