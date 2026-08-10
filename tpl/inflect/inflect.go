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

// Package inflect provides template functions for the inflection of words.
package inflect

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	_inflect "github.com/gobuffalo/flect"
	"github.com/spf13/cast"
)

// New returns a new instance of the inflect-namespaced template functions.
func New() *Namespace {
	return &Namespace{}
}

// Namespace provides template functions for the "inflect" namespace.
type Namespace struct{}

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
		return _inflect.Ordinalize(word), nil
	}

	return humanize(word), nil
}

var (
	// camelCaseBoundary matches a lowercase letter or digit followed by an
	// uppercase letter, i.e. a camelCase boundary. It deliberately does not
	// match other characters (e.g. punctuation such as Unicode quotation
	// marks) followed by an uppercase letter, so humanize does not insert a
	// space after an opening quotation mark.
	camelCaseBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

	// humanizeSeparator matches the separators that are replaced with a
	// space when humanizing.
	humanizeSeparator = regexp.MustCompile(`[-_]+`)
)

// humanize returns the humanized form of s.
//
// It inserts a space at camelCase boundaries (a lowercase letter or digit
// followed by an uppercase letter), replaces the separators - and _ with
// spaces, collapses runs of whitespace into a single space, lowercases the
// result and uppercases the first letter.
func humanize(s string) string {
	s = camelCaseBoundary.ReplaceAllString(s, "${1} ${2}")
	s = humanizeSeparator.ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return ""
	}
	s = strings.ToLower(s)
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// Pluralize returns the plural form of the single word in v.
func (ns *Namespace) Pluralize(v any) (string, error) {
	word, err := cast.ToStringE(v)
	if err != nil {
		return "", err
	}

	return _inflect.Pluralize(word), nil
}

// Singularize returns the singular form of a single word in v.
func (ns *Namespace) Singularize(v any) (string, error) {
	word, err := cast.ToStringE(v)
	if err != nil {
		return "", err
	}

	return _inflect.Singularize(word), nil
}
