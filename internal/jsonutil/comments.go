// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2025 The Linux Foundation

// Package jsonutil provides utilities for working with JSON files,
// particularly those that allow non-standard features like comments
// (common in JavaScript/TypeScript tooling configurations).
package jsonutil

import "strings"

// RemoveComments removes // and /* */ style comments from JSON content.
// This is useful for parsing configuration files from the JavaScript ecosystem
// (package.json, tsconfig.json, .eslintrc.json, etc.) that often contain
// comments despite not being valid JSON.
//
// The function handles:
//   - Single-line comments (//)
//   - Multi-line block comments (/* */)
//   - Comments that span multiple lines
//   - Inline block comments
//   - Preserves strings containing // or /* that aren't actual comments
//   - Preserves line structure (empty lines maintained for better error messages)
func RemoveComments(jsonStr string) string {
	result := make([]byte, 0, len(jsonStr))
	inString, escaped, inBlockComment := false, false, false
	lineStart := 0
	lineHasBlockComment := false

	for i := 0; i < len(jsonStr); {
		if inBlockComment {
			switch {
			case strings.HasPrefix(jsonStr[i:], "*/"):
				i += 2
				inBlockComment = false
			case jsonStr[i] == '\n':
				result = trimCommentOnlyLine(result, lineStart)
				result = append(result, '\n')
				i++
				lineStart = len(result)
			default:
				i++
			}
			continue
		}

		if inString {
			c := jsonStr[i]
			result = append(result, c)
			i++
			if c == '\n' {
				lineStart = len(result)
				lineHasBlockComment = false
				continue
			}
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}

		switch {
		case jsonStr[i] == '"':
			inString = true
			result = append(result, jsonStr[i])
			i++
		case strings.HasPrefix(jsonStr[i:], "//"):
			for len(result) > 0 && (result[len(result)-1] == ' ' || result[len(result)-1] == '\t') {
				result = result[:len(result)-1]
			}
			for i < len(jsonStr) && jsonStr[i] != '\n' {
				i++
			}
		case strings.HasPrefix(jsonStr[i:], "/*"):
			i += 2
			inBlockComment = true
			lineHasBlockComment = true
		case jsonStr[i] == '\n':
			if lineHasBlockComment {
				result = trimCommentOnlyLine(result, lineStart)
			}
			result = append(result, jsonStr[i])
			i++
			lineStart = len(result)
			lineHasBlockComment = false
		default:
			result = append(result, jsonStr[i])
			i++
		}
	}

	if lineHasBlockComment {
		result = trimCommentOnlyLine(result, lineStart)
	}
	return string(result)
}

func trimCommentOnlyLine(line []byte, start int) []byte {
	for _, c := range line[start:] {
		if c != ' ' && c != '\t' {
			return line
		}
	}
	return line[:start]
}

// findLineCommentOutsideString finds the index of // that's not inside a string.
// Returns -1 if no line comment is found outside of strings.
func findLineCommentOutsideString(line string) int {
	inString := false
	escaped := false

	for i := 0; i < len(line); i++ {
		char := line[i]

		if escaped {
			escaped = false
			continue
		}

		if char == '\\' {
			escaped = true
			continue
		}

		if char == '"' {
			inString = !inString
			continue
		}

		if !inString && i < len(line)-1 && line[i] == '/' && line[i+1] == '/' {
			return i
		}
	}

	return -1
}

// StripTrailingCommas removes trailing commas from JSON content.
// This is useful for parsing JSON5-style configurations that allow trailing commas.
//
// Note: This is a basic implementation and may not handle all edge cases.
// For complex JSON5 parsing, consider using a dedicated JSON5 parser library.
func StripTrailingCommas(jsonStr string) string {
	result := make([]byte, 0, len(jsonStr))
	inString, escaped := false, false

	for i := 0; i < len(jsonStr); i++ {
		c := jsonStr[i]
		if inString {
			result = append(result, c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}

		if c == '"' {
			inString = true
			result = append(result, c)
			continue
		}
		if c != ',' {
			result = append(result, c)
			continue
		}

		next := i + 1
		for next < len(jsonStr) && (jsonStr[next] == ' ' || jsonStr[next] == '\t' || jsonStr[next] == '\n' || jsonStr[next] == '\r') {
			next++
		}
		if next == len(jsonStr) || (jsonStr[next] != '}' && jsonStr[next] != ']') {
			result = append(result, c)
		}
	}

	return string(result)
}
