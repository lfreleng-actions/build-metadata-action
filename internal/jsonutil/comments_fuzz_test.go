// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 Copilot <223556219+Copilot@users.noreply.github.com>

package jsonutil

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func jsonFuzzValuesEqual(input, output string) bool {
	if !json.Valid([]byte(input)) || !json.Valid([]byte(output)) {
		return false
	}

	decode := func(text string) (any, bool) {
		var value any
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		if err := decoder.Decode(&value); err != nil {
			return nil, false
		}
		return value, true
	}

	expected, ok := decode(input)
	if !ok {
		return false
	}
	actual, ok := decode(output)
	return ok && reflect.DeepEqual(actual, expected)
}

func jsonFuzzLineCountPreserved(input, output string) bool {
	return strings.Count(input, "\n") == strings.Count(output, "\n")
}

func removeCommentsFuzzContract(input, output string) bool {
	return jsonFuzzValuesEqual(input, output) &&
		jsonFuzzLineCountPreserved(input, output)
}

func TestJSONFuzzOraclesRejectWrongResults(t *testing.T) {
	if jsonFuzzValuesEqual(`{"a":1}`, `{"a":2}`) {
		t.Fatal("value oracle accepted a changed JSON value")
	}
	if removeCommentsFuzzContract("{\n\"a\":1\n}", `{"a":1}`) {
		t.Fatal("line-count oracle accepted removed lines")
	}
}

func FuzzJSONComments(f *testing.F) {
	for _, seed := range []string{
		`{"include":["src/**/*.ts"]}`,
		`{"a":"/*"}`,
		`{"a":",}"}`,
		`{"url":"https://example.com","quote":"escaped \" // marker"}`,
		"{\n/* block comment\n*/\n\"a\":1\n}",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		withoutComments := RemoveComments(input)
		if !jsonFuzzLineCountPreserved(input, withoutComments) {
			t.Fatalf("RemoveComments changed the line count: %q", input)
		}
		if !json.Valid([]byte(input)) {
			return
		}

		if !jsonFuzzValuesEqual(input, withoutComments) {
			t.Fatalf("RemoveComments changed a valid JSON value: %q", input)
		}

		withoutCommas := StripTrailingCommas(input)
		if !jsonFuzzValuesEqual(input, withoutCommas) {
			t.Fatalf("StripTrailingCommas changed a valid JSON value: %q", input)
		}
	})
}
