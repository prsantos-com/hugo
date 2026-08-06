// Copyright 2017 The Hugo Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package transform

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/gobuffalo/flect"
	"github.com/spf13/cast"
)

// Humanize returns the humanized form of v.
//
// If v is either an integer or a string containing an integer
// value, the behavior is to add the appropriate ordinal.
func (ns *Namespace) Humanize(v any) (string, error) {
	word, err := cast.ToStringE(v)
	if err != nil {
		return "", err
	}

	if word == "" {
		return "", nil
	}

	_, ok := v.(int)            // original param was literal int value
	_, err = strconv.Atoi(word) // original param was string containing an int value
	if ok || err == nil {
		return flect.Ordinalize(word), nil
	}

	return humanize(word), nil
}

// humanize returns the humanized form of s: camelCase words are split, word
// separators (e.g. "-" and "_") are replaced with spaces, and the first letter
// is capitalized.
//
// Unlike the splitting in gobuffalo/flect, no space is inserted after a
// non-letter/non-digit character such as the low quotation mark "„", see
// issue 15126.
func humanize(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}

	var b strings.Builder
	first := true
	inWord := false
	prevLowerDigit := false
	lastWasSpace := false
	lastWasPunct := false

	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			// A camelCase boundary is only a lower case letter or digit
			// followed by an upper case letter; non-letter/non-digit
			// characters such as quotation marks must not insert a space.
			if inWord && prevLowerDigit && unicode.IsUpper(r) {
				b.WriteByte(' ')
			}
			switch {
			case first:
				b.WriteRune(unicode.ToUpper(r))
				first = false
			case lastWasPunct:
				// Preserve the case of a letter following punctuation,
				// e.g. the "T" in "Painting „Title“".
				b.WriteRune(r)
			default:
				b.WriteRune(unicode.ToLower(r))
			}
			inWord = true
			prevLowerDigit = unicode.IsLower(r) || unicode.IsDigit(r)
			lastWasSpace = false
			lastWasPunct = false
		case unicode.IsSpace(r):
			if b.Len() > 0 && !lastWasSpace {
				b.WriteByte(' ')
				lastWasSpace = true
			}
			inWord = false
			prevLowerDigit = false
			lastWasPunct = false
		default:
			if r == '-' || r == '_' {
				// Word separators are replaced by a single space.
				if b.Len() > 0 && !lastWasSpace {
					b.WriteByte(' ')
					lastWasSpace = true
				}
				lastWasPunct = false
			} else {
				// Preserve punctuation such as quotation marks as-is.
				b.WriteRune(r)
				lastWasSpace = false
				lastWasPunct = true
			}
			inWord = false
			prevLowerDigit = false
		}
	}

	return strings.TrimSpace(b.String())
}
