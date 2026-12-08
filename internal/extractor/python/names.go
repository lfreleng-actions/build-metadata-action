// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Linux Foundation

package python

import (
	"regexp"
	"strings"
)

// nameSeparators matches a run of the characters that the packaging
// specifications treat as one separator in a project name.
var nameSeparators = regexp.MustCompile(`[-_.]+`)

// distributionName returns a project name as it appears in the file
// names of the project's wheels and source distributions: lower case,
// with each run of dashes, underscores and dots replaced by one
// underscore. It is the normalisation the binary distribution format
// and PEP 625 specify for the name part of a file name, so
// "python-nss-ng" gives "python_nss_ng" and "Zope.Interface" gives
// "zope_interface".
func distributionName(name string) string {
	return strings.ToLower(nameSeparators.ReplaceAllString(name, "_"))
}
