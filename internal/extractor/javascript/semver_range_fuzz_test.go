// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 Copilot <223556219+Copilot@users.noreply.github.com>

package javascript

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func majorRangesValid(ranges []majorRange) bool {
	for _, r := range ranges {
		if r.lo < 0 || r.lo > r.hi {
			return false
		}
	}
	return true
}

func majorRangesEqualConcatenation(got, a, b []majorRange) bool {
	want := append(slices.Clone(a), b...)
	return slices.Equal(got, want)
}

func rangeContainedInAny(candidate majorRange, ranges []majorRange) bool {
	for _, r := range ranges {
		if r.lo <= candidate.lo && candidate.hi <= r.hi {
			return true
		}
	}
	return false
}

func intersectionRangesContained(intersection, a, b []majorRange) bool {
	for _, r := range intersection {
		if !rangeContainedInAny(r, a) || !rangeContainedInAny(r, b) {
			return false
		}
	}
	return true
}

func rangesAdmitMajor(ranges []majorRange, major int) bool {
	return admitsMajor(ranges, major)
}

func hasUnsafeSemverNumericComponent(spec string) bool {
	const maxSafeNumber = "9007199254740991"

	for _, alternative := range strings.Split(spec, "||") {
		for _, field := range strings.Fields(alternative) {
			operand := strings.TrimLeft(field, "<>=^~v")
			if suffix := strings.IndexAny(operand, "-+"); suffix >= 0 {
				operand = operand[:suffix]
			}
			for _, part := range strings.Split(operand, ".") {
				if part == "" || part == "x" || part == "X" || part == "*" {
					break
				}
				numeric := true
				for _, digit := range part {
					if digit < '0' || digit > '9' {
						numeric = false
						break
					}
				}
				if numeric && (len(part) > len(maxSafeNumber) ||
					(len(part) == len(maxSafeNumber) && part > maxSafeNumber)) {
					return true
				}
			}
		}
	}
	return false
}

func unsafeSemverComponentsRejected(spec string, parsed bool) bool {
	return !hasUnsafeSemverNumericComponent(spec) || !parsed
}

func TestSemverRangeFuzzOraclesRejectWrongResults(t *testing.T) {
	if majorRangesValid([]majorRange{{lo: 2, hi: 1}}) {
		t.Fatal("range oracle accepted a negative-width range")
	}
	if majorRangesEqualConcatenation([]majorRange{{1, 1}}, []majorRange{{1, 1}}, []majorRange{{2, 2}}) {
		t.Fatal("union oracle accepted a missing alternative")
	}
	if intersectionRangesContained([]majorRange{{1, 2}}, []majorRange{{2, 2}}, []majorRange{{1, 2}}) {
		t.Fatal("intersection oracle accepted a range outside its left operand")
	}
	if rangesAdmitMajor([]majorRange{{4, 4}}, 3) {
		t.Fatal("version oracle accepted a range that omits its version")
	}
	overflow := "^9223372036854775807"
	if !unsafeSemverComponentsRejected(overflow, false) {
		t.Fatal("overflow oracle rejected a correct refusal")
	}
	if unsafeSemverComponentsRejected(overflow, true) {
		t.Fatal("overflow oracle accepted a successful parse")
	}
	ignoredOverflow := "1.x.9007199254740992"
	if !unsafeSemverComponentsRejected(ignoredOverflow, true) {
		t.Fatal("oracle rejected an unsafe component after a wildcard")
	}
}

func FuzzAdmittedMajors(f *testing.F) {
	for _, seed := range []struct {
		a, b                string
		major, minor, patch uint16
	}{
		{"^2", "^4", 1, 2, 3},
		{">=1 <3", "2.x", 0, 0, 0},
		{"1 - 2", "1", 0, 0, 0},
		{"9223372036854775807", "", 0, 0, 0},
		{"^9223372036854775807", "", 0, 0, 0},
		{"^0.0.9223372036854775807", "", 0, 0, 0},
		{"1.x.9007199254740992", "", 0, 0, 0},
	} {
		f.Add(seed.a, seed.b, seed.major, seed.minor, seed.patch)
	}

	f.Fuzz(func(t *testing.T, a, b string, major, minor, patch uint16) {
		leftRanges, aOK := admittedMajors(a)
		rightRanges, bOK := admittedMajors(b)
		if !unsafeSemverComponentsRejected(a, aOK) {
			t.Fatalf("unsafe numeric component in %q was accepted: %v", a, leftRanges)
		}
		if !unsafeSemverComponentsRejected(b, bOK) {
			t.Fatalf("unsafe numeric component in %q was accepted: %v", b, rightRanges)
		}
		if aOK && !majorRangesValid(leftRanges) {
			t.Fatalf("invalid ranges for %q: %v", a, leftRanges)
		}
		if bOK && !majorRangesValid(rightRanges) {
			t.Fatalf("invalid ranges for %q: %v", b, rightRanges)
		}

		if aOK && bOK {
			union, ok := admittedMajors(a + "||" + b)
			if !ok || !majorRangesEqualConcatenation(union, leftRanges, rightRanges) {
				t.Fatalf("union of %q and %q = %v, %t; want concatenation of %v and %v",
					a, b, union, ok, leftRanges, rightRanges)
			}
		}

		if aOK && bOK && !strings.Contains(a, "||") && !strings.Contains(b, "||") {
			intersection, ok := admittedMajors(a + " " + b)
			if ok && !intersectionRangesContained(intersection, leftRanges, rightRanges) {
				t.Fatalf("intersection of %q and %q = %v, %t; want ranges contained in both operands",
					a, b, intersection, ok)
			}
		}

		version := strconv.Itoa(int(major)) + "." +
			strconv.Itoa(int(minor)) + "." + strconv.Itoa(int(patch))
		for _, spec := range []string{
			version,
			"^" + version,
			"~" + version,
			">=" + version,
			"<=" + version,
			"v" + version,
		} {
			ranges, ok := admittedMajors(spec)
			if !ok || !rangesAdmitMajor(ranges, int(major)) {
				t.Fatalf("%q does not admit generated major %d: %v, %t", spec, major, ranges, ok)
			}
		}
	})
}
